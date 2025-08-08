package logic

import (
	"context"
	"time"

	"golang-blog-api/internal/svc"
	"golang-blog-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPostsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPostsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPostsLogic {
	return &GetPostsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPostsLogic) GetPosts(searchTerm string) (resp *types.GetPostsResponse, err error) {
	posts, err := l.svcCtx.BlogPostModel.FindAll(l.ctx, searchTerm)
	if err != nil {
		return nil, err
	}

	var blogPosts []types.BlogPost
	for _, post := range posts {
		blogPost := types.BlogPost{
			ID:        post.ID.Hex(),
			Title:     post.Title,
			Content:   post.Content,
			Category:  post.Category,
			Tags:      post.Tags,
			CreatedAt: post.CreatedAt.Format(time.RFC3339),
			UpdatedAt: post.UpdatedAt.Format(time.RFC3339),
		}
		blogPosts = append(blogPosts, blogPost)
	}

	resp = &types.GetPostsResponse{
		Posts: blogPosts,
	}

	return resp, nil
}
