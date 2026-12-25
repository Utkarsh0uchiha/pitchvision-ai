package health

import (
	"net/http"

	"github.com/Utkarsh0uchiha/pitchvision-ai/services/api/internal/apierror"
)

func HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			apierror.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")

			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	}
}
