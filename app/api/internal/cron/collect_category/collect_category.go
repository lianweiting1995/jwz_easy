package collect_category

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"time"

	"jwz_easy/app/api/internal/cron"

	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
)

type collectCategoryCron struct {
	*cron.Config
}

type cateResp struct {
	Msg  string     `json:"msg"`
	Code int        `json:"code"`
	Data []cateList `json:"data"`
}

type cateList struct {
	ID    uint   `json:"categoryId"`
	Name  string `json:"name"`
	Image string `json:"image"`
	List  []cate `json:"list"`
}

type cate struct {
	ID     uint   `json:"categoryId"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	Number uint   `json:"Num"`
}

var categoryUrl = "http://121.62.23.33:8898/api.php/Book/getCategory"

func (c *collectCategoryCron) Handle(ctx context.Context) {
	// 获取多个父类数据
	sourceCates, err := getSourceData(ctx)
	if err != nil {
		g.Log().Error(ctx, err)
		return
	}

	parentRelation, err := saveParentCategory(ctx, sourceCates)
	if err != nil {
		g.Log().Error(ctx, err)
		return
	}

	err = saveChildCategory(ctx, sourceCates, parentRelation)
	if err != nil {
		g.Log().Error(ctx, err)
	}
}

// getSourceData 获取源数据
func getSourceData(ctx context.Context) ([]cateList, error) {
	// 是否开启代理
	proxy, err := g.Cfg().Get(ctx, "proxy.url")
	if err != nil {
		return nil, err
	}

	transport := &http.Transport{
		// 跳过 https 验证
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	if proxy.String() != "" {
		proxyUrl, err := url.Parse(proxy.String())
		if err != nil {
			return nil, err
		}
		transport.Proxy = http.ProxyURL(proxyUrl)
	}
	client := http.Client{
		Transport: transport,
		Timeout:   2 * time.Second, // 超时控制
	}

	req, err := http.NewRequestWithContext(ctx, "GET", categoryUrl, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var respData cateResp
	err = json.Unmarshal(result, &respData)
	if err != nil {
		return nil, err
	}

	return respData.Data, err
}

// saveParentCategory 保存父类数据，存储新的分类
func saveParentCategory(ctx context.Context, sourceCates []cateList) (map[uint]uint, error) {
	sourceCatesId := map[string]uint{}
	var sourceNames []string
	for _, val := range sourceCates {
		sourceNames = append(sourceNames, val.Name)
		sourceCatesId[val.Name] = val.ID
	}

	// 获取已有的分类ID
	parentResult, err := dao.Category.Ctx(ctx).
		WhereIn("name", sourceNames).
		Fields("id", "name").
		All("pid = 0")
	if err != nil {
		return nil, err
	}

	// 获取已有的父类
	var categorys []entity.Category
	err = parentResult.Structs(&categorys)
	if err != nil {
		return nil, err
	}
	parentCatesMap := map[string]uint{}
	for _, cateVal := range categorys {
		parentCatesMap[cateVal.Name] = cateVal.Id
	}

	// 新增父类
	var parentCreate []entity.Category
	for _, sourceCateVal := range sourceCates {
		if _, ok := parentCatesMap[sourceCateVal.Name]; !ok {
			parentCreate = append(parentCreate, entity.Category{
				Name:     sourceCateVal.Name,
				Icon:     sourceCateVal.Image,
				Pid:      0,
				SourceId: sourceCateVal.ID,
			})
		}
	}
	if len(parentCreate) > 0 {
		_, err = dao.Category.Ctx(ctx).Insert(parentCreate)
		if err != nil {
			return nil, err
		}
	}

	// 获取新增后的的父类
	parentResult, err = dao.Category.Ctx(ctx).
		WhereIn("name", sourceNames).
		Fields("id", "name").
		All("pid = 0")
	if err != nil {
		return nil, err
	}
	err = parentResult.Structs(&categorys)

	relation := map[uint]uint{}
	for _, val := range categorys {
		if _, ok := sourceCatesId[val.Name]; ok {
			relation[sourceCatesId[val.Name]] = val.Id
		}
	}

	return relation, err
}

// saveChildCategory 保存子类数据
func saveChildCategory(ctx context.Context, sourceCates []cateList, parentRelation map[uint]uint) error {
	for _, parentVal := range sourceCates {
		var names []string
		if pid, ok := parentRelation[parentVal.ID]; ok {
			for _, childVal := range parentVal.List {
				names = append(names, childVal.Name)
			}
			// 获取已有的分类
			result, err := dao.Category.Ctx(ctx).
				WhereIn("name", names).
				Where("pid = ?", pid).
				Fields("id", "name").
				All()
			if err != nil {
				return err
			}
			var childCates []entity.Category
			err = result.Structs(&childCates)
			if err != nil {
				return err
			}

			// 已存在的分类
			alreadyCates := map[string]uint{}
			for _, val := range childCates {
				alreadyCates[val.Name] = val.Id
			}

			var create []entity.Category
			// 等待新增的数据
			for _, val := range parentVal.List {
				if _, ok := alreadyCates[val.Name]; !ok {
					create = append(create, entity.Category{
						Pid:      int(pid),
						Name:     val.Name,
						Icon:     val.Image,
						Number:   val.Number,
						SourceId: val.ID,
					})
				}
			}
			if len(create) > 0 {
				_, err := dao.Category.Ctx(ctx).Insert(create)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// NewICollectCategoryCron 采集分类任务，定时采集，新增书籍分类
func NewICollectCategoryCron() cron.ICron {
	return &collectCategoryCron{}
}
