package logic

import (
	"context"
	"errors"

	"golang-blog-api/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/mongo"
)

type DeletePostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeletePostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeletePostLogic {
	return &DeletePostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeletePostLogic) DeletePost(id string) error {
	if id == "" {
		return errors.New("id is required")
	}

	err := l.svcCtx.BlogPostModel.Delete(l.ctx, id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("post not found")
		}
		return err
	}

	return nil
}
