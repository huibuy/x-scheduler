package inner

import (
	"net/http"

	"github.com/bestsolana/go-kit/rest/httpx"
	"x-scheduler/internal/logic/inner"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"
)

func DeleteTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeleteTaskRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := inner.NewDeleteTaskLogic(r.Context(), svcCtx)
		resp, err := l.DeleteTask(&req)
		httpx.Response(w, resp, err)
	}
}
