package github

import (
	"context"
	"fmt"
	"sort"

	gogithub "github.com/google/go-github/v62/github"
)

// fetchAllComments 获取所有评论（处理分页）
func (c *Client) fetchAllComments(ctx context.Context, owner, repo string, number int) ([]Comment, error) {
	var allComments []Comment
	opts := &gogithub.IssueListCommentsOptions{
		ListOptions: gogithub.ListOptions{PerPage: 100},
	}

	for {
		comments, resp, err := c.restClient.Issues.ListComments(ctx, owner, repo, number, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch comments: %w", err)
		}

		allComments = append(allComments, convertComments(comments)...)

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allComments, nil
}

// fetchReactions 获取 reactions（处理分页）
func (c *Client) fetchReactions(ctx context.Context, owner, repo string, issueNumber int) ([]Reaction, error) {
	var allReactions []*gogithub.Reaction
	opts := &gogithub.ListOptions{PerPage: 100}

	for {
		reactions, resp, err := c.restClient.Reactions.ListIssueReactions(ctx, owner, repo, issueNumber, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch reactions: %w", err)
		}

		allReactions = append(allReactions, reactions...)

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return convertReactions(allReactions), nil
}

// convertComments 将 go-github 的 IssueComment 转换为自定义 Comment 类型
func convertComments(ghComments []*gogithub.IssueComment) []Comment {
	comments := make([]Comment, 0, len(ghComments))
	for _, c := range ghComments {
		if c == nil {
			continue
		}
		comments = append(comments, Comment{
			Author:    c.GetUser().GetLogin(),
			CreatedAt: c.GetCreatedAt().Time,
			Body:      c.GetBody(),
			Reactions: []Reaction{}, // reactions 需要单独获取
		})
	}
	return comments
}

// convertReactions 将 go-github 的 Reaction 转换为自定义 Reaction 类型
func convertReactions(ghReactions []*gogithub.Reaction) []Reaction {
	// 统计每种 emoji 的数量
	reactionMap := make(map[string]int)
	for _, r := range ghReactions {
		if r == nil {
			continue
		}
		emoji := convertReactionContent(r.GetContent())
		reactionMap[emoji]++
	}

	// 转换为 Reaction 切片
	reactions := make([]Reaction, 0, len(reactionMap))
	for emoji, count := range reactionMap {
		reactions = append(reactions, Reaction{
			Emoji: emoji,
			Count: count,
		})
	}

	// 按 emoji 排序（保证输出稳定）
	sort.Slice(reactions, func(i, j int) bool {
		return reactions[i].Emoji < reactions[j].Emoji
	})

	return reactions
}

// convertReactionContent 将 GitHub API 的 reaction content 转换为 emoji
func convertReactionContent(content string) string {
	emojiMap := map[string]string{
		"+1":       "👍",
		"-1":       "👎",
		"laugh":    "😄",
		"confused": "😕",
		"heart":    "❤️",
		"hooray":   "🎉",
		"rocket":   "🚀",
		"eyes":     "👀",
	}
	if emoji, ok := emojiMap[content]; ok {
		return emoji
	}
	return content
}

// extractLabels 提取标签名
func extractLabels(ghLabels []*gogithub.Label) []string {
	labels := make([]string, 0, len(ghLabels))
	for _, l := range ghLabels {
		if l != nil {
			labels = append(labels, l.GetName())
		}
	}
	return labels
}

// fetchAllReviewComments 获取所有 Review Comments（处理分页）
func (c *Client) fetchAllReviewComments(ctx context.Context, owner, repo string, number int) ([]Comment, error) {
	var allComments []Comment
	opts := &gogithub.PullRequestListCommentsOptions{
		ListOptions: gogithub.ListOptions{PerPage: 100},
	}

	for {
		comments, resp, err := c.restClient.PullRequests.ListComments(ctx, owner, repo, number, opts)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch review comments: %w", err)
		}

		for _, c := range comments {
			if c == nil {
				continue
			}
			allComments = append(allComments, Comment{
				Author:    c.GetUser().GetLogin(),
				CreatedAt: c.GetCreatedAt().Time,
				Body:      c.GetBody(),
				Reactions: []Reaction{},
			})
		}

		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return allComments, nil
}

// sortCommentsByTime 按时间正序排序评论
func sortCommentsByTime(comments []Comment) {
	sort.Slice(comments, func(i, j int) bool {
		return comments[i].CreatedAt.Before(comments[j].CreatedAt)
	})
}
