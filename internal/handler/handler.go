package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"project_test/golang/internal/models"
	"project_test/golang/internal/service"
	"strconv"

	"github.com/gorilla/mux"
)

type UsersHandler struct {
	UsersService *service.UserService
	DB           *sql.DB
}

func NewUsersHandler(usersService *service.UserService) *UsersHandler {
	return &UsersHandler{
		UsersService: usersService,
	}
}

func getUserIDFromCtx(r *http.Request) int {
	if v := r.Context().Value("user_id"); v != nil {
		if uid, ok := v.(int); ok && uid > 0 {
			return uid
		}
	}
	return 1
}

func (h *UsersHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	pid, _ := strconv.Atoi(mux.Vars(r)["id"])
	var in struct {
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	userID := getUserIDFromCtx(r)
	id, err := h.UsersService.CreateReview(r.Context(), &models.Review{
		UserID: userID, ProductID: pid, Rating: in.Rating, Comment: in.Comment,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": map[string]any{"review_id": id}})
}

func (h *UsersHandler) UpdateReview(w http.ResponseWriter, r *http.Request) {
	rid, _ := strconv.Atoi(mux.Vars(r)["id"])
	var in struct {
		Rating  int    `json:"rating"`
		Comment string `json:"comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	userID := getUserIDFromCtx(r)
	if err := h.UsersService.UpdateReview(r.Context(), rid, userID, in.Rating, in.Comment); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *UsersHandler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	rid, _ := strconv.Atoi(mux.Vars(r)["id"])
	userID := getUserIDFromCtx(r)
	// TODO: อ่าน role/admin จาก context จริง ๆ
	isAdmin := false

	if err := h.UsersService.DeleteReview(r.Context(), rid, userID, isAdmin); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func (h *UsersHandler) ListReviewsByProduct(w http.ResponseWriter, r *http.Request) {
	pid, _ := strconv.Atoi(mux.Vars(r)["id"])
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, total, err := h.UsersService.ListReviewsByProduct(r.Context(), pid, page, limit)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{
		"status": "success",
		"data":   map[string]any{"items": items, "page": page, "limit": limit, "total": total},
	})
}

func (h *UsersHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Password  string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	id, err := h.UsersService.Register(r.Context(), &models.User{
		FirstName: in.FirstName, LastName: in.LastName, Email: in.Email,
	}, in.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": map[string]any{"user_id": id}})
}

func (h *UsersHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	u, err := h.UsersService.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": map[string]any{"user_id": u.ID}})
}

func (h *UsersHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	items, total, err := h.UsersService.ListProducts(r.Context(), models.ListProductsQuery{
		Search: q.Get("search"),
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": "success",
		"data":   map[string]any{"items": items, "page": page, "limit": limit, "total": total},
	})
}

func (h *UsersHandler) GetProductByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	d, err := h.UsersService.GetProductByID(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"status": "success", "data": d})
}
