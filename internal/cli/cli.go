package cli

import (
	"fmt"
	"os"

	"github.com/Bingbinxu/issue2md/internal/config"
	"github.com/Bingbinxu/issue2md/internal/converter"
	"github.com/Bingbinxu/issue2md/internal/github"
	"github.com/Bingbinxu/issue2md/internal/parser"
)

// Run 是 CLI 的主入口函数
// 参数: 命令行参数（不包括程序名）
// 返回: 退出码（0 表示成功，非 0 表示失败）
func Run(args []string) int {
	// 1. 加载配置
	cfg, err := config.Load(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	// 2. 验证配置
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	// 3. 解析 URL
	resource, err := parser.Parse(cfg.URL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	// 4. 创建 GitHub 客户端
	client := github.NewClient(cfg.Token)

	// 5. 根据资源类型获取数据并转换为 Markdown
	var markdown string
	converterOpts := converter.Options{
		IncludeReactions: cfg.IncludeReactions,
		EnableUserLinks:  cfg.EnableUserLinks,
		OwnerRepo:        resource.Owner + "/" + resource.Repo,
	}

	switch resource.Type {
	case parser.ResourceTypeIssue:
		data, err := client.FetchIssue(resource.Owner, resource.Repo, resource.Number)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		markdown = converter.ConvertIssue(data, converterOpts)

	case parser.ResourceTypePR:
		data, err := client.FetchPullRequest(resource.Owner, resource.Repo, resource.Number)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		markdown = converter.ConvertPullRequest(data, converterOpts)

	case parser.ResourceTypeDiscussion:
		data, err := client.FetchDiscussion(resource.Owner, resource.Repo, resource.Number)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			return 1
		}
		markdown = converter.ConvertDiscussion(data, converterOpts)

	default:
		fmt.Fprintf(os.Stderr, "Error: Unknown resource type: %s\n", resource.Type)
		return 1
	}

	// 6. 输出到 stdout 或文件
	if cfg.OutputPath == "" {
		fmt.Print(markdown)
	} else {
		if err := os.WriteFile(cfg.OutputPath, []byte(markdown), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error: Cannot write to file: %v\n", err)
			return 1
		}
	}

	return 0
}
