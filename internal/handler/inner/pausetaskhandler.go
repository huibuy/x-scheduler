package inner

import (
	"net/http"

	"github.com/bestsolana/go-kit/rest/httpx"
	"x-scheduler/internal/logic/inner"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"
)

func PauseTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PauseTaskRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := inner.NewPauseTaskLogic(r.Context(), svcCtx)
		resp, err := l.PauseTask(&req)
		httpx.Response(w, resp, err)
	}
}
