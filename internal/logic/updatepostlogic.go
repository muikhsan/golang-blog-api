package logic

import (
	"context"
	"errors"
	"time"

	"golang-blog-api/internal/models"
	"golang-blog-api/internal/svc"
	"golang-blog-api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/mongo"
)

type UpdatePostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePostLogic {
	return &UpdatePostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePostLogic) UpdatePost(id string, req *types.UpdatePostRequest) (resp *types.BlogPost, err error) {
	if id == "" {
		return nil, errors.New("id is required")
	}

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

	// Create updated post model
	post := &models.BlogPost{
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Tags:     req.Tags,
	}

	// Update in database
	updatedPost, err := l.svcCtx.BlogPostModel.Update(l.ctx, id, post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("post not found")
		}
		return nil, err
	}

	// Convert to response type
	resp = &types.BlogPost{
		ID:        updatedPost.ID.Hex(),
		Title:     updatedPost.Title,
		Content:   updatedPost.Content,
		Category:  updatedPost.Category,
		Tags:      updatedPost.Tags,
		CreatedAt: updatedPost.CreatedAt.Format(time.RFC3339),
		UpdatedAt: updatedPost.UpdatedAt.Format(time.RFC3339),
	}

	return resp, nil
}
