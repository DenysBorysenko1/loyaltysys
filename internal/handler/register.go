package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"gophermart/internal/authjwt"
	"gophermart/internal/dto"
	"gophermart/internal/service"

	"go.uber.org/zap"
)

func Register(auth service.AuthServiceInterface, log *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
		if err != nil {
			log.Info("read register body", zap.Error(err))
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		var req dto.RegisterRequest
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		if req.Login == "" || req.Password == "" {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		token, err := auth.Register(req.Login, req.Password)
		if err != nil {
			if errors.Is(err, service.ErrLoginTaken) {
				http.Error(w, "Conflict", http.StatusConflict)
				return
			}
			log.Info("register failed", zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		authjwt.SetAuthCookie(w, token)
		w.WriteHeader(http.StatusOK)
	}
}
