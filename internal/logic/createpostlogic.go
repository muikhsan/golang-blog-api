package logic

import (
	"context"
	"errors"
	"time"

	"golang-blog-api/internal/models"
	"golang-blog-api/internal/svc"
	"golang-blog-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePostLogic {
	return &CreatePostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreatePostLogic) CreatePost(req *types.CreatePostRequest) (resp *types.BlogPost, err error) {
	// Validate required fields
	if req.Title == "" {
		return nil, errors.New("title is required")
	}
	if req.Content == "" {
		return nil, errors.New("content is required")
	}
	if req.Category == "" {
		return nil, errors.New("category is required")
	}

	// Create blog post model
	post := &models.BlogPost{
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Tags:     req.Tags,
	}

	// Save to database
	createdPost, err := l.svcCtx.BlogPostModel.Create(l.ctx, post)
	if err != nil {
		return nil, err
	}

	// Convert to response type
	resp = &types.BlogPost{
		ID:        createdPost.ID.Hex(),
		Title:     createdPost.Title,
		Content:   createdPost.Content,
		Category:  createdPost.Category,
		Tags:      createdPost.Tags,
		CreatedAt: createdPost.CreatedAt.Format(time.RFC3339),
		UpdatedAt: createdPost.UpdatedAt.Format(time.RFC3339),
	}

	return resp, nil
}
