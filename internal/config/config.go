package config

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// Config 表示运行时配置
type Config struct {
	// 必需参数
	URL string // GitHub URL

	// 可选参数
	OutputPath       string // 空字符串表示 stdout
	Token            string // GitHub Token
	IncludeReactions bool   // --reactions flag
	EnableUserLinks  bool   // --user-links flag
}

// Load 从命令行参数和环境变量加载配置
// 优先级: 命令行参数 > 环境变量
func Load(args []string) (*Config, error) {
	return load(args)
}

func load(args []string) (*Config, error) {
	cfg := &Config{}

	// 定义命令行参数
	fs := flag.NewFlagSet("issue2md", flag.ContinueOnError)
	fs.StringVar(&cfg.OutputPath, "o", "", "Output to file (default: stdout)")
	fs.StringVar(&cfg.OutputPath, "output", "", "Output to file (default: stdout)")
	fs.BoolVar(&cfg.IncludeReactions, "r", false, "Include reactions statistics")
	fs.BoolVar(&cfg.IncludeReactions, "reactions", false, "Include reactions statistics")
	fs.BoolVar(&cfg.EnableUserLinks, "l", false, "Convert usernames to GitHub links")
	fs.BoolVar(&cfg.EnableUserLinks, "user-links", false, "Convert usernames to GitHub links")
	fs.StringVar(&cfg.Token, "token", "", "GitHub Personal Access Token")

	// 解析命令行参数
	if err := fs.Parse(args); err != nil {
		return nil, fmt.Errorf("failed to parse arguments: %w", err)
	}

	// 获取 URL（位置参数）
	if fs.NArg() < 1 {
		return nil, fmt.Errorf("missing required argument: GitHub URL")
	}
	cfg.URL = fs.Arg(0)

	// 从环境变量读取 Token（如果命令行未指定）
	if cfg.Token == "" {
		if envToken := os.Getenv("GITHUB_TOKEN"); envToken != "" {
			cfg.Token = envToken
		}
	}

	return cfg, nil
}

// Validate 验证配置的有效性
func (c *Config) Validate() error {
	// 检查 URL 是否为空
	if strings.TrimSpace(c.URL) == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	// 检查 OutputPath（如果指定）
	// 这里简化处理，实际文件写入时再检查
	// 更严格的检查可以尝试创建文件，但会有副作用

	return nil
}
