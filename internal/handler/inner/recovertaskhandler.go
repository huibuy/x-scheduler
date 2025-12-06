package inner

import (
	"net/http"

	"github.com/bestsolana/go-kit/rest/httpx"
	"x-scheduler/internal/logic/inner"
	"x-scheduler/internal/svc"
	"x-scheduler/internal/types"
)

func RecoverTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RecoverTaskRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := inner.NewRecoverTaskLogic(r.Context(), svcCtx)
		resp, err := l.RecoverTask(&req)
		httpx.Response(w, resp, err)
	}
}
