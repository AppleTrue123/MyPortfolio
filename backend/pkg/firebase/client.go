package firebaseclient

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

// ConfigFromEnv builds a service account JSON from env vars.
func ConfigFromEnv() ([]byte, error) {
	cred := map[string]string{
		"type":                        "service_account",
		"project_id":                  os.Getenv("FIREBASE_PROJECT_ID"),
		"private_key_id":              os.Getenv("FIREBASE_PRIVATE_KEY_ID"),
		"private_key":                 strings.ReplaceAll(os.Getenv("FIREBASE_PRIVATE_KEY"), "\\n", "\n"),
		"client_email":                os.Getenv("FIREBASE_CLIENT_EMAIL"),
		"client_id":                   os.Getenv("FIREBASE_CLIENT_ID"),
		"auth_uri":                    os.Getenv("FIREBASE_AUTH_URI"),
		"token_uri":                   os.Getenv("FIREBASE_TOKEN_URI"),
		"auth_provider_x509_cert_url": "https://www.googleapis.com/oauth2/v1/certs",
	}
	return json.Marshal(cred)
}

// NewApp initializes Firebase app with service account credentials from env.
func NewApp(ctx context.Context) (*firebase.App, error) {
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		return nil, fmt.Errorf("FIREBASE_PROJECT_ID environment variable is not set")
	}
	
	creds, err := ConfigFromEnv()
	if err != nil {
		return nil, err
	}
	opt := option.WithCredentialsJSON(creds)
	
	// 创建 Firebase 配置，包含项目 ID
	config := &firebase.Config{
		ProjectID: projectID,
	}
	
	return firebase.NewApp(ctx, config, opt)
}
