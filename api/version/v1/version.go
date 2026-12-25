package v1

import "github.com/gogf/gf/v2/frame/g"

type GetOneReq struct {
	g.Meta `path:"/version"  method:"get" tags:"版本" summary:"版本代码" `
}

type GetOneRes struct {
	Version string `json:"version"`
}
