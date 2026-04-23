package httptransport

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"my-diplom/internal/repo"
	"my-diplom/internal/service"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/rs/zerolog"
)

type contextKey string

const userContextKey contextKey = "user"

//go:embed swagger.yaml
var swaggerYAML []byte

type Handler struct {
	auth       *service.AuthService
	management *service.ManagementService
	cookieName string
	sessionTTL time.Duration
	logger     zerolog.Logger
}

func NewHandler(auth *service.AuthService, management *service.ManagementService, cookieName string, sessionTTL time.Duration, logger zerolog.Logger) *Handler {
	return &Handler{
		auth:       auth,
		management: management,
		cookieName: cookieName,
		sessionTTL: sessionTTL,
		logger:     logger,
	}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.handleHealth)
	mux.HandleFunc("/swagger", h.handleSwaggerUI)
	mux.HandleFunc("/swagger.yaml", h.handleSwaggerYAML)
	mux.HandleFunc("POST /register", h.handleRegister)
	mux.HandleFunc("POST /login", h.handleLogin)
	mux.HandleFunc("POST /logout", h.handleLogout)

	mux.Handle("/about", h.authMiddleware(http.HandlerFunc(h.handleAbout)))
	mux.Handle("GET /acl-names", h.authMiddleware(http.HandlerFunc(h.handleListACLNames)))
	mux.Handle("POST /acl-names", h.authMiddleware(http.HandlerFunc(h.handleCreateACLName)))
	mux.Handle("DELETE /acl-names/{id}", h.authMiddleware(http.HandlerFunc(h.handleDeleteACLName)))
	mux.Handle("POST /nurseries", h.authMiddleware(http.HandlerFunc(h.handleCreateNursery)))
	mux.Handle("POST /nurseries/{id}/percents", h.authMiddleware(http.HandlerFunc(h.handleCreateNurseryPercent)))
	mux.Handle("POST /nurseries/{id}/confirm", h.authMiddleware(http.HandlerFunc(h.handleConfirmNursery)))
	mux.Handle("POST /nurseries/{id}/start-invest", h.authMiddleware(http.HandlerFunc(h.handleStartInvest)))
	mux.Handle("POST /nurseries/{id}/stop-invest", h.authMiddleware(http.HandlerFunc(h.handleStopInvest)))
	mux.Handle("POST /nurseries/{id}/insestitions/start", h.authMiddleware(http.HandlerFunc(h.handleStartInsestition)))
	mux.Handle("POST /nurseries/{id}/insestitions/{insestition_id}/confirm", h.authMiddleware(http.HandlerFunc(h.handleConfirmInsestition)))
	mux.Handle("POST /nurseries/{id}/insestitions/{insestition_id}/early-finish", h.authMiddleware(http.HandlerFunc(h.handleEarlyFinishInsestition)))
	mux.Handle("GET /insestitions/me", h.authMiddleware(http.HandlerFunc(h.handleMyInsestitions)))

	return h.loggingMiddleware(mux)
}

type registerRequest struct {
	Name       string `json:"name"`
	Surname    string `json:"surname"`
	Patronymic string `json:"patronymic"`
	Login      string `json:"login"`
	Password   string `json:"password"`
	Phone      string `json:"phone"`
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type createACLNameRequest struct {
	Name string `json:"name"`
}

type createNurseryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type createNurseryPercentRequest struct {
	Percent int `json:"percent"`
	Months  int `json:"months"`
}

type startInsestitionRequest struct {
	PercentID        int64  `json:"percent_id"`
	MoneyStart       uint64 `json:"money_start"`
	StartInvestition string `json:"start_investition"`
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.normalize()
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := h.auth.Register(r.Context(), service.RegisterInput{
		Name:       req.Name,
		Surname:    req.Surname,
		Patronymic: req.Patronymic,
		Login:      req.Login,
		Password:   req.Password,
		Phone:      req.Phone,
	})
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":         user.ID,
		"name":       user.Name,
		"surname":    user.Surname,
		"patronymic": user.Patronymic,
		"login":      user.Login,
		"is_admin":   user.IsAdmin,
		"phone":      user.Phone,
	})
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.normalize()
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	token, user, err := h.auth.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid login or password")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(h.sessionTTL),
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "logged in",
		"user": map[string]any{
			"id":         user.ID,
			"name":       user.Name,
			"surname":    user.Surname,
			"patronymic": user.Patronymic,
			"login":      user.Login,
			"is_admin":   user.IsAdmin,
			"phone":      user.Phone,
		},
	})
}

func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(h.cookieName)
	if err == nil && cookie.Value != "" {
		h.auth.Logout(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

func (h *Handler) handleAbout(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "about page for authenticated users",
		"user": map[string]any{
			"id":         user.ID,
			"name":       user.Name,
			"surname":    user.Surname,
			"patronymic": user.Patronymic,
			"login":      user.Login,
			"is_admin":   user.IsAdmin,
			"phone":      user.Phone,
		},
	})
}

func (h *Handler) handleListACLNames(w http.ResponseWriter, r *http.Request) {
	acls, err := h.management.ListACLNames(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, acls)
}

func (h *Handler) handleCreateACLName(w http.ResponseWriter, r *http.Request) {
	var req createACLNameRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.normalize()
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	acl, err := h.management.CreateACLName(r.Context(), req.Name)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, acl)
}

func (h *Handler) handleDeleteACLName(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDFromPath(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	err = h.management.DeleteACLName(r.Context(), id)
	if err != nil {
		if errors.Is(err, repo.ErrACLNameNotFound) {
			writeError(w, http.StatusNotFound, "acl_name not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "acl_name deleted"})
}

func (h *Handler) handleCreateNursery(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createNurseryRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.normalize()
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	nursery, err := h.management.CreateNursery(r.Context(), user.ID, req.Name, req.Description)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusCreated, nursery)
}

func (h *Handler) handleCreateNurseryPercent(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	nurseryID, err := parseIDFromPath(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req createNurseryPercentRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.management.CreateNurseryPercent(r.Context(), user, nurseryID, req.Percent, req.Months)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			writeError(w, http.StatusForbidden, "forbidden")
		case errors.Is(err, service.ErrNurseryNotConfirmed):
			writeError(w, http.StatusConflict, "nursery is not confirmed")
		case errors.Is(err, repo.ErrNurseryNotFound):
			writeError(w, http.StatusNotFound, "nursery not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) handleConfirmNursery(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseIDFromPath(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	err = h.management.ConfirmNursery(r.Context(), user, id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			writeError(w, http.StatusForbidden, "forbidden")
		case errors.Is(err, repo.ErrNurseryNotFound):
			writeError(w, http.StatusNotFound, "nursery not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "nursery confirmed"})
}

func (h *Handler) handleStartInvest(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseIDFromPath(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	err = h.management.StartInvest(r.Context(), user, id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			writeError(w, http.StatusForbidden, "forbidden")
		case errors.Is(err, service.ErrNurseryNotConfirmed):
			writeError(w, http.StatusConflict, "nursery is not confirmed")
		case errors.Is(err, service.ErrInvestAlreadyStarted):
			writeError(w, http.StatusConflict, "invest already started")
		case errors.Is(err, repo.ErrNurseryNotFound):
			writeError(w, http.StatusNotFound, "nursery not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "invest started"})
}

func (h *Handler) handleStopInvest(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseIDFromPath(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	err = h.management.StopInvest(r.Context(), user, id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			writeError(w, http.StatusForbidden, "forbidden")
		case errors.Is(err, service.ErrNurseryNotConfirmed):
			writeError(w, http.StatusConflict, "nursery is not confirmed")
		case errors.Is(err, service.ErrInvestAlreadyStopped):
			writeError(w, http.StatusConflict, "invest already stopped")
		case errors.Is(err, repo.ErrNurseryNotFound):
			writeError(w, http.StatusNotFound, "nursery not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "invest stopped"})
}

func (h *Handler) handleStartInsestition(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	nurseryID, err := parseIDFromPath(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req startInsestitionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartInvestition)
	if err != nil {
		writeError(w, http.StatusBadRequest, "start_investition must be in YYYY-MM-DD format")
		return
	}

	item, err := h.management.StartInvestment(r.Context(), user, nurseryID, req.PercentID, req.MoneyStart, startDate)
	if err != nil {
		switch {
		case errors.Is(err, repo.ErrNurseryNotFound):
			writeError(w, http.StatusNotFound, "nursery not found")
		case errors.Is(err, repo.ErrNurseryPercentNotFound):
			writeError(w, http.StatusNotFound, "nursery percent not found")
		case errors.Is(err, service.ErrNurseryNotConfirmed):
			writeError(w, http.StatusConflict, "nursery is not confirmed")
		case errors.Is(err, service.ErrNurseryInvestNotEnabled):
			writeError(w, http.StatusConflict, "nursery invest is not enabled")
		case errors.Is(err, service.ErrInvalidInvestmentPeriod):
			writeError(w, http.StatusConflict, "invalid investment period")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) handleConfirmInsestition(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	nurseryID, err := parseIDFromPath(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	insestitionID, err := parseIDFromPath(r.PathValue("insestition_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid insestition_id")
		return
	}

	err = h.management.ConfirmInsestition(r.Context(), user, nurseryID, insestitionID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			writeError(w, http.StatusForbidden, "forbidden")
		case errors.Is(err, service.ErrNurseryNotConfirmed):
			writeError(w, http.StatusConflict, "nursery is not confirmed")
		case errors.Is(err, service.ErrInsestitionAlreadyConfirmed):
			writeError(w, http.StatusConflict, "insestition already confirmed")
		case errors.Is(err, repo.ErrNurseryNotFound):
			writeError(w, http.StatusNotFound, "nursery not found")
		case errors.Is(err, repo.ErrInsestitionNotFound):
			writeError(w, http.StatusNotFound, "insestition not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "insestition confirmed"})
}

func (h *Handler) handleMyInsestitions(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	filter, err := parseInsestitionFilter(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	items, err := h.management.GetMyInsestitions(r.Context(), user.ID, filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) handleEarlyFinishInsestition(w http.ResponseWriter, r *http.Request) {
	user, ok := userFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	nurseryID, err := parseIDFromPath(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	insestitionID, err := parseIDFromPath(r.PathValue("insestition_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid insestition_id")
		return
	}

	err = h.management.EarlyFinishInsestition(r.Context(), user, nurseryID, insestitionID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			writeError(w, http.StatusForbidden, "forbidden")
		case errors.Is(err, service.ErrNurseryNotConfirmed):
			writeError(w, http.StatusConflict, "nursery is not confirmed")
		case errors.Is(err, repo.ErrNurseryNotFound):
			writeError(w, http.StatusNotFound, "nursery not found")
		case errors.Is(err, repo.ErrInsestitionNotFound):
			writeError(w, http.StatusNotFound, "insestition not found")
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "insestition finished early"})
}

func parseInsestitionFilter(r *http.Request) (repo.InsestitionFilter, error) {
	status := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status")))
	if status == "" {
		status = "all"
	}
	switch status {
	case "all", "confirmed", "rejected":
	default:
		return repo.InsestitionFilter{}, fmt.Errorf("status must be one of: all, confirmed, rejected")
	}

	sortBy := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sort")))
	if sortBy == "" {
		sortBy = "money_start_desc"
	}
	switch sortBy {
	case "money_start_asc", "money_start_desc", "money_end_asc", "money_end_desc":
	default:
		return repo.InsestitionFilter{}, fmt.Errorf("sort must be one of: money_start_asc, money_start_desc, money_end_asc, money_end_desc")
	}

	var dateFromPtr *time.Time
	var dateToPtr *time.Time

	dateFromRaw := strings.TrimSpace(r.URL.Query().Get("date_from"))
	if dateFromRaw != "" {
		dateFrom, err := time.Parse("2006-01-02", dateFromRaw)
		if err != nil {
			return repo.InsestitionFilter{}, fmt.Errorf("date_from must be in YYYY-MM-DD format")
		}
		dateFromPtr = &dateFrom
	}

	dateToRaw := strings.TrimSpace(r.URL.Query().Get("date_to"))
	if dateToRaw != "" {
		dateTo, err := time.Parse("2006-01-02", dateToRaw)
		if err != nil {
			return repo.InsestitionFilter{}, fmt.Errorf("date_to must be in YYYY-MM-DD format")
		}
		dateToPtr = &dateTo
	}

	return repo.InsestitionFilter{
		Status:   status,
		DateFrom: dateFromPtr,
		DateTo:   dateToPtr,
		SortBy:   sortBy,
	}, nil
}

func (h *Handler) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) handleSwaggerYAML(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(swaggerYAML)
}

func (h *Handler) handleSwaggerUI(w http.ResponseWriter, r *http.Request) {
	specURL := "/swagger.yaml"
	if r.TLS != nil {
		specURL = fmt.Sprintf("https://%s/swagger.yaml", r.Host)
	}

	page := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Swagger UI</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: "%s",
      dom_id: "#swagger-ui",
      presets: [SwaggerUIBundle.presets.apis],
    });
  </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, page, specURL)
}

func (h *Handler) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(h.cookieName)
		if err != nil || cookie.Value == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		user, err := h.auth.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, service.ErrUnauthorized) {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userFromContext(ctx context.Context) (*repo.User, bool) {
	user, ok := ctx.Value(userContextKey).(*repo.User)
	return user, ok
}

func parseIDFromPath(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (r *registerRequest) normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Surname = strings.TrimSpace(r.Surname)
	r.Patronymic = strings.TrimSpace(r.Patronymic)
	r.Login = strings.TrimSpace(r.Login)
	r.Phone = strings.TrimSpace(r.Phone)
}

func (r registerRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name, validation.Required, validation.Length(1, 100)),
		validation.Field(&r.Surname, validation.Required, validation.Length(1, 100)),
		validation.Field(&r.Patronymic, validation.Length(0, 100)),
		validation.Field(&r.Login, validation.Required, validation.Length(3, 64)),
		validation.Field(&r.Password, validation.Required, validation.Length(6, 255)),
		validation.Field(&r.Phone, validation.Length(0, 25)),
	)
}

func (r *loginRequest) normalize() {
	r.Login = strings.TrimSpace(r.Login)
}

func (r loginRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Login, validation.Required, validation.Length(3, 64)),
		validation.Field(&r.Password, validation.Required, validation.Length(1, 255)),
	)
}

func (r *createACLNameRequest) normalize() {
	r.Name = strings.TrimSpace(r.Name)
}

func (r createACLNameRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name, validation.Required, validation.Length(1, 255)),
	)
}

func (r *createNurseryRequest) normalize() {
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
}

func (r createNurseryRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name, validation.Required, validation.Length(1, 255)),
		validation.Field(&r.Description, validation.Length(0, 1000)),
	)
}

func (r createNurseryPercentRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Percent, validation.Required, validation.Min(1), validation.Max(100)),
		validation.Field(&r.Months, validation.Required, validation.Min(1)),
	)
}

func (r startInsestitionRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.PercentID, validation.Required, validation.Min(int64(1))),
		validation.Field(&r.MoneyStart, validation.Required, validation.Min(uint64(1))),
		validation.Field(&r.StartInvestition, validation.Required),
	)
}

func (h *Handler) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		lrw := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(lrw, r)

		h.logger.Info().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Int("status", lrw.statusCode).
			Dur("duration", time.Since(start)).
			Msg("http request")
	})
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *loggingResponseWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}
