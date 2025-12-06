package inner

import (
	"net/http"

	"github.com/bestsolana/go-kit/rest/httpx"
	"x-scheduler/internal/logic/inner"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"
)

func CancelTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CancelTaskRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := inner.NewCancelTaskLogic(r.Context(), svcCtx)
		resp, err := l.CancelTask(&req)
		httpx.Response(w, resp, err)
	}
}
