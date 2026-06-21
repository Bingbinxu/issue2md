package config

import (
	"flag"
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		envVars map[string]string
		want    *Config
		wantErr bool
	}{
		{
			name: "basic usage with URL only",
			args: []string{"https://github.com/user/repo/issues/1"},
			want: &Config{
				URL:              "https://github.com/user/repo/issues/1",
				OutputPath:       "",
				Token:            "",
				IncludeReactions: false,
				EnableUserLinks:  false,
			},
			wantErr: false,
		},
		{
			name: "with output file",
			args: []string{"-o", "output.md", "https://github.com/user/repo/issues/1"},
			want: &Config{
				URL:              "https://github.com/user/repo/issues/1",
				OutputPath:       "output.md",
				Token:            "",
				IncludeReactions: false,
				EnableUserLinks:  false,
			},
			wantErr: false,
		},
		{
			name: "with all flags",
			args: []string{"-o", "output.md", "-r", "-l", "--token", "ghp_xxx", "https://github.com/user/repo/issues/1"},
			want: &Config{
				URL:              "https://github.com/user/repo/issues/1",
				OutputPath:       "output.md",
				Token:            "ghp_xxx",
				IncludeReactions: true,
				EnableUserLinks:  true,
			},
			wantErr: false,
		},
		{
			name: "token from environment variable",
			args: []string{"https://github.com/user/repo/issues/1"},
			envVars: map[string]string{
				"GITHUB_TOKEN": "ghp_env",
			},
			want: &Config{
				URL:              "https://github.com/user/repo/issues/1",
				OutputPath:       "",
				Token:            "ghp_env",
				IncludeReactions: false,
				EnableUserLinks:  false,
			},
			wantErr: false,
		},
		{
			name: "command line token overrides environment variable",
			args: []string{"--token", "ghp_cli", "https://github.com/user/repo/issues/1"},
			envVars: map[string]string{
				"GITHUB_TOKEN": "ghp_env",
			},
			want: &Config{
				URL:              "https://github.com/user/repo/issues/1",
				OutputPath:       "",
				Token:            "ghp_cli",
				IncludeReactions: false,
				EnableUserLinks:  false,
			},
			wantErr: false,
		},
		{
			name:    "missing URL",
			args:    []string{},
			wantErr: true,
		},
		{
			name:    "missing URL with flags only",
			args:    []string{"-o", "output.md", "-r"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 隔离环境变量：先清除，再按测试用例设置
			prevToken := os.Getenv("GITHUB_TOKEN")
			os.Unsetenv("GITHUB_TOKEN")
			defer os.Setenv("GITHUB_TOKEN", prevToken)

			for k, v := range tt.envVars {
				os.Setenv(k, v)
				defer os.Unsetenv(k)
			}

			// 重置 flag.CommandLine（避免测试间干扰）
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ContinueOnError)

			got, err := load(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}

			// 比较结果
			if got.URL != tt.want.URL {
				t.Errorf("Load() URL = %v, want %v", got.URL, tt.want.URL)
			}
			if got.OutputPath != tt.want.OutputPath {
				t.Errorf("Load() OutputPath = %v, want %v", got.OutputPath, tt.want.OutputPath)
			}
			if got.Token != tt.want.Token {
				t.Errorf("Load() Token = %v, want %v", got.Token, tt.want.Token)
			}
			if got.IncludeReactions != tt.want.IncludeReactions {
				t.Errorf("Load() IncludeReactions = %v, want %v", got.IncludeReactions, tt.want.IncludeReactions)
			}
			if got.EnableUserLinks != tt.want.EnableUserLinks {
				t.Errorf("Load() EnableUserLinks = %v, want %v", got.EnableUserLinks, tt.want.EnableUserLinks)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				URL: "https://github.com/user/repo/issues/1",
			},
			wantErr: false,
		},
		{
			name: "valid config with output path",
			config: &Config{
				URL:        "https://github.com/user/repo/issues/1",
				OutputPath: "output.md",
			},
			wantErr: false,
		},
		{
			name: "empty URL",
			config: &Config{
				URL: "",
			},
			wantErr: true,
		},
		{
			name: "whitespace URL",
			config: &Config{
				URL: "   ",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
