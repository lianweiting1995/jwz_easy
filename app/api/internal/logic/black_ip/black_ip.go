package black_ip

import (
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"time"
)

type sBlackIp struct {
}

func init() {
	service.RegisterBlackIp(New())
}

func New() service.IBlackIp {
	return &sBlackIp{}
}

// CheckBlackList 检测IP黑名单
func (s *sBlackIp) CheckBlackList(ctx context.Context, input model.CheckBlackListInput) bool {
	var blackIp entity.BlackIp
	// 获取IP是否存在黑名单内
	_ = dao.BlackIp.Ctx(ctx).Cache(gdb.CacheOption{
		Duration: 10 * time.Minute,
		Name:     fmt.Sprintf("black_ip:%s", input.IP),
		Force:    true,
	}).Where("value = ?", input.IP).Scan(&blackIp)

	if blackIp.Value != "" {
		return true
	}

	return false
}
