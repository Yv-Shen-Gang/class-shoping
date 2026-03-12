package logic

import (
	"context"

	"class-srv/class"
	"class-srv/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddClassLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddClassLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddClassLogic {
	return &AddClassLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddClassLogic) AddClass(in *class.AddClassReq) (*class.AddClassResp, error) {
	// todo: add your logic here and delete this line

	return &class.AddClassResp{}, nil
}
