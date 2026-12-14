package operations

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/smartschool-id/smartschool/backend/internal/modules/identity"
	"github.com/smartschool-id/smartschool/backend/internal/platform/auth"
)

type Handler struct {
	service *Service
	issuer  *auth.TokenIssuer
}

func NewHandler(service *Service, issuer *auth.TokenIssuer) *Handler {
	return &Handler{service: service, issuer: issuer}
}

func RegisterRoutes(api *echo.Group, h *Handler) {
	authMw := identity.AuthMiddleware(h.issuer)
	manager := identity.RequireRoles("superadmin", "operator")
	canteen := identity.RequireRoles("superadmin", "operator", "bendahara")

	visitors := api.Group("/visitors", authMw)
	visitors.GET("", h.listVisitors)
	visitors.POST("", h.checkIn)
	visitors.PATCH("/:id/checkout", h.checkOut)

	books := api.Group("/books", authMw)
	books.GET("", h.listBooks)
	books.POST("", h.addBook, manager)
	loans := api.Group("/book-loans", authMw)
	loans.GET("", h.listLoans)
	loans.POST("", h.borrowBook, manager)
	loans.PATCH("/:id/return", h.returnBook, manager)

	products := api.Group("/canteen/products", authMw)
	products.GET("", h.listProducts)
	products.POST("", h.addProduct, canteen)
	products.PATCH("/:id", h.restock, canteen)
	sales := api.Group("/canteen/sales", authMw)
	sales.GET("", h.listSales)
	sales.POST("", h.recordSale, canteen)

	letters := api.Group("/letters", authMw)
	letters.GET("", h.listLetters)
	letters.POST("", h.addLetter, manager)
}

// ---------- Buku Tamu ----------

type visitorRequest struct {
	FullName    string `json:"full_name"`
	Institution string `json:"institution"`
	Purpose     string `json:"purpose"`
	Phone       string `json:"phone"`
	HostName    string `json:"host_name"`
}

func (h *Handler) checkIn(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req visitorRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	visitor, err := h.service.CheckInVisitor(c.Request().Context(), claims.TenantID,
		req.FullName, req.Institution, req.Purpose, req.Phone, req.HostName, claims.Subject)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"visitor": visitor})
}

func (h *Handler) checkOut(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	if err := h.service.CheckOutVisitor(c.Request().Context(), claims.TenantID, c.Param("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "tamu tidak ditemukan / sudah checkout")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "checked_out"})
}

func (h *Handler) listVisitors(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListVisitors(c.Request().Context(), claims.TenantID, c.QueryParam("date"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

// ---------- Perpustakaan ----------

type bookRequest struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	ISBN   string `json:"isbn"`
	Copies int    `json:"copies"`
}

func (h *Handler) addBook(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req bookRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	book, err := h.service.AddBook(c.Request().Context(), claims.TenantID, req.Title, req.Author, req.ISBN, req.Copies)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"book": book})
}

func (h *Handler) listBooks(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListBooks(c.Request().Context(), claims.TenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type borrowRequest struct {
	BookID    string `json:"book_id"`
	StudentID string `json:"student_id"`
	DueDate   string `json:"due_date"`
}

func (h *Handler) borrowBook(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req borrowRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	loan, err := h.service.BorrowBook(c.Request().Context(), claims.TenantID, req.BookID, req.StudentID, req.DueDate)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"loan": loan})
}

func (h *Handler) returnBook(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	if err := h.service.ReturnBook(c.Request().Context(), claims.TenantID, c.Param("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "peminjaman tidak ditemukan / sudah dikembalikan")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "returned"})
}

func (h *Handler) listLoans(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	active := c.QueryParam("active") == "1"
	items, err := h.service.ListLoans(c.Request().Context(), claims.TenantID, c.QueryParam("student_id"), active)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

// ---------- Kantin ----------

type productRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

func (h *Handler) addProduct(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req productRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	product, err := h.service.AddProduct(c.Request().Context(), claims.TenantID, req.Name, req.Price, req.Stock)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"product": product})
}

func (h *Handler) listProducts(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListProducts(c.Request().Context(), claims.TenantID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

type restockRequest struct {
	AddStock int   `json:"add_stock"`
	Active   *bool `json:"active"`
}

func (h *Handler) restock(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req restockRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if err := h.service.Restock(c.Request().Context(), claims.TenantID, c.Param("id"), req.AddStock, req.Active); err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "produk tidak ditemukan")
		}
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "updated"})
}

type saleRequest struct {
	Items         []SaleItem `json:"items"`
	BuyerStudentID string    `json:"buyer_student_id"`
	PaidWith      string     `json:"paid_with"`
}

func (h *Handler) recordSale(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req saleRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	sale, err := h.service.RecordSale(c.Request().Context(), claims.TenantID,
		req.BuyerStudentID, req.PaidWith, claims.Subject, req.Items)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"sale": sale})
}

func (h *Handler) listSales(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListSales(c.Request().Context(), claims.TenantID, c.QueryParam("date"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}

// ---------- Surat & Arsip ----------

type letterRequest struct {
	Direction     string `json:"direction"`
	Number        string `json:"number"`
	LetterDate    string `json:"letter_date"`
	Subject       string `json:"subject"`
	Correspondent string `json:"correspondent"`
	Summary       string `json:"summary"`
	AttachmentKey string `json:"attachment_key"`
}

func (h *Handler) addLetter(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	var req letterRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	letter, err := h.service.AddLetter(c.Request().Context(), claims.TenantID,
		req.Direction, req.Number, req.LetterDate, req.Subject, req.Correspondent, req.Summary, req.AttachmentKey, claims.Subject)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return c.JSON(http.StatusCreated, map[string]any{"letter": letter})
}

func (h *Handler) listLetters(c echo.Context) error {
	claims, err := identity.ClaimsFrom(c)
	if err != nil {
		return err
	}
	items, err := h.service.ListLetters(c.Request().Context(), claims.TenantID, c.QueryParam("direction"))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "operation failed")
	}
	return c.JSON(http.StatusOK, map[string]any{"items": items})
}
