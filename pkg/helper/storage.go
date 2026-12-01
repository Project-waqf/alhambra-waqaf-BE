package helper

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

// Upload and Delete store files in a Supabase Storage bucket (S3-compatible
// object storage under the hood), replacing the previous ImageKit
// integration. Supabase Storage is addressed here through its REST API
// using the project's service_role key, which bypasses Row Level Security,
// rather than the raw S3 protocol -- this needs no extra SDK dependency and
// keeps the exact same Upload/Delete signatures used across every feature
// (wakaf, news, asset, partner, admin profile), so no caller changes are
// required.

// CREATE RANDOM STRING

const charset = "abcdefghijklmnopqrstuvwxyz" +
	"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

var seededRand *rand.Rand = rand.New(
	rand.NewSource(time.Now().UnixNano()))

func autoGenerate(length int, charset string) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

func String(length int) string {
	return autoGenerate(length, charset)
}

func fileCheck(fileheader *multipart.FileHeader, tipe string) bool {

	// file size max 5MB
	size := fileheader.Size
	if size > 5*1024*1024 {
		return false
	}

	fileExt := filepath.Ext(fileheader.Filename)
	fileExtension := strings.ToLower(fileExt)

	if tipe == "image" {
		if fileExtension == ".jpeg" || fileExtension == ".jpg" || fileExtension == ".png" {
			return true
		}
	}
	return false
}

func contentTypeFromExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	default:
		return "application/octet-stream"
	}
}

// supabaseStorageConfig reads connection details for the Supabase Storage
// REST API from the environment. SUPABASE_STORAGE_BUCKET defaults to
// "uploads" so existing deployments only need the URL + key to be set.
func supabaseStorageConfig() (baseURL, bucket, serviceKey string, err error) {
	baseURL = strings.TrimRight(os.Getenv("SUPABASE_URL"), "/")
	serviceKey = os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	bucket = os.Getenv("SUPABASE_STORAGE_BUCKET")
	if bucket == "" {
		bucket = "uploads"
	}

	if baseURL == "" || serviceKey == "" {
		return "", "", "", errors.New("supabase storage is not configured: set SUPABASE_URL and SUPABASE_SERVICE_ROLE_KEY")
	}
	return baseURL, bucket, serviceKey, nil
}

func Upload(c echo.Context, file multipart.File, fileheader *multipart.FileHeader, tipe string) (string, string, error) {

	// check file type
	if isImage := fileCheck(fileheader, "image"); !isImage {
		return "", "", errors.New("file not an image")
	}

	baseURL, bucket, serviceKey, err := supabaseStorageConfig()
	if err != nil {
		return "", "", err
	}

	folder := tipe // "news", "wakaf", "asset", "profile", "partner"

	timestamp := strconv.Itoa(int(time.Now().Unix()))
	ext := filepath.Ext(fileheader.Filename)
	fileName := autoGenerate(10, fileheader.Filename) + timestamp + ext
	objectPath := folder + "/" + fileName

	buf := bytes.NewBuffer(nil)
	if _, err := io.Copy(buf, file); err != nil {
		return "", "", err
	}

	uploadURL := fmt.Sprintf("%s/storage/v1/object/%s/%s", baseURL, bucket, objectPath)
	req, err := http.NewRequest(http.MethodPost, uploadURL, bytes.NewReader(buf.Bytes()))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+serviceKey)
	req.Header.Set("apikey", serviceKey)
	req.Header.Set("Content-Type", contentTypeFromExt(ext))
	req.Header.Set("x-upsert", "true")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", errors.New("error when upload file: " + err.Error())
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("error when upload file: supabase storage returned %d: %s", resp.StatusCode, string(body))
	}

	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", baseURL, bucket, objectPath)

	// objectPath (e.g. "wakaf/abc123.jpg") is stored as the file identifier
	// and handed back unchanged to Delete() later, exactly like the
	// ImageKit FileID was before.
	return objectPath, publicURL, nil
}

func Delete(fileId string) error {

	if fileId == "" {
		return errors.New("empty file id")
	}

	baseURL, bucket, serviceKey, err := supabaseStorageConfig()
	if err != nil {
		return err
	}

	deleteURL := fmt.Sprintf("%s/storage/v1/object/%s/%s", baseURL, bucket, fileId)
	req, err := http.NewRequest(http.MethodDelete, deleteURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+serviceKey)
	req.Header.Set("apikey", serviceKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("supabase storage delete returned %d: %s", resp.StatusCode, string(body))
	}

	var parsed map[string]interface{}
	_ = json.Unmarshal(body, &parsed)

	return nil
}
