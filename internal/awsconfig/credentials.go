// Project: Tribunal contributors
// Author: Indrit Zeqiri

package awsconfig

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
)

const (
	accessKeyEnv      = "TRIBUNAL_AWS_ACCESS_KEY_ID"
	secretKeyEnv      = "TRIBUNAL_AWS_SECRET_ACCESS_KEY"
	sessionTokenEnv   = "TRIBUNAL_AWS_SESSION_TOKEN"
	credentialsSource = "tribunal-explicit-environment"
	maxCredentialSize = 8192
)

func explicitCredentialProvider() aws.CredentialsProvider {
	return aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
		access := os.Getenv(accessKeyEnv)
		secret := os.Getenv(secretKeyEnv)
		token := os.Getenv(sessionTokenEnv)
		if !validCredential(access) || !validCredential(secret) || (token != "" && !validCredential(token)) {
			return aws.Credentials{}, errAWSCredentials
		}
		return aws.Credentials{AccessKeyID: access, SecretAccessKey: secret, SessionToken: token, Source: credentialsSource}, nil
	})
}

func validCredential(value string) bool {
	if len(value) == 0 || len(value) > maxCredentialSize {
		return false
	}
	for _, r := range value {
		if r < '!' || r > '~' {
			return false
		}
	}
	return true
}
