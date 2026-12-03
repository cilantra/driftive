package config

import "testing"

func TestValidateGithubAuth(t *testing.T) {
	tests := []struct {
		name    string
		appID   int64
		keyFile string
		token   string
		repoUrl string
		wantErr bool
	}{
		{"no app flags, PAT in url is allowed", 0, "", "", "https://tok@github.com/o/r", false},
		{"no app flags, github-token is allowed", 0, "", "tok", "https://github.com/o/r", false},
		{"app with plain url", 1, "k.pem", "", "https://github.com/o/r", false},
		{"app without repo-url", 1, "k.pem", "", "", false},
		{"app id without keyfile", 1, "", "", "", true},
		{"keyfile without app id", 0, "k.pem", "", "", true},
		{"app and github-token", 1, "k.pem", "tok", "", true},
		{"app and PAT in url", 1, "k.pem", "", "https://tok@github.com/o/r", true},
		{"app and non-https url", 1, "k.pem", "", "git@github.com:o/r.git", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGithubAuth(tt.appID, tt.keyFile, tt.token, tt.repoUrl)
			if (err != nil) != tt.wantErr {
				t.Fatalf("got err=%v, wantErr=%v", err, tt.wantErr)
			}
		})
	}
}
