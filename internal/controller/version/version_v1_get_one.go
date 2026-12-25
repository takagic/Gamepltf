package version

import (
	"context"

	v1 "gamepltf/api/version/v1"
)

func (c *ControllerV1) GetOne(ctx context.Context, req *v1.GetOneReq) (res *v1.GetOneRes, err error) {
	res = &v1.GetOneRes{}
	res.Version = "v1.0.0"
	return
}
