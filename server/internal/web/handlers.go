package web

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"bee-happy/server/internal/auth"
	"bee-happy/server/internal/domain"
	"bee-happy/server/internal/sse"
	"bee-happy/server/internal/store"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

type Handler struct {
	Store *store.Store
	Hub   *sse.Hub
	Tpl   *template.Template
}

func NewHandler(st *store.Store, hub *sse.Hub) (*Handler, error) {
	tpl, err := template.New("").Funcs(tmplFuncs).ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Handler{Store: st, Hub: hub, Tpl: tpl}, nil
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	staticSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic("web: static embed: " + err.Error())
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))
	mux.HandleFunc("GET /{$}", h.home)
	mux.HandleFunc("GET /events", h.sse)
	mux.HandleFunc("GET /checkin", h.checkin)
	mux.HandleFunc("GET /checkin/partials/orders", h.checkinOrdersPartial)
	mux.HandleFunc("GET /checkin/partials/sheet", h.checkinSheetPartial)
	mux.HandleFunc("GET /checkin/partials/clear-sheet", h.checkinClearSheet)
	mux.HandleFunc("POST /checkin/confirm", h.checkinConfirm)
	mux.HandleFunc("GET /inventory", h.inventory)
	mux.HandleFunc("GET /inventory/partials/rows", h.inventoryRowsPartial)
	mux.HandleFunc("POST /inventory/adj", h.inventoryAdj)
	mux.HandleFunc("GET /admin", h.adminGet)
	mux.HandleFunc("POST /admin/login", h.adminLogin)
	mux.HandleFunc("POST /admin/logout", h.adminLogout)
	mux.HandleFunc("POST /admin/order", h.adminRequire(h.adminAddOrder))
	mux.HandleFunc("POST /admin/import-csv", h.adminRequire(h.adminImportCSV))
	mux.HandleFunc("POST /admin/inv", h.adminRequire(h.adminSetInv))
	mux.HandleFunc("POST /admin/reset", h.adminRequire(h.adminReset))
	return mux
}

func (h *Handler) adminRequire(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !auth.ValidAdmin(r) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

type homeVM struct {
	Title        string
	Total, Done, Pend int
}

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	total := len(st.Orders)
	done := 0
	for _, o := range st.Orders {
		if o.CheckedIn {
			done++
		}
	}
	vm := homeVM{Title: "Bee Delivery Day", Total: total, Done: done, Pend: total - done}
	h.render(w, "home.html", vm)
}

type sheetVM struct {
	O          *domain.Order
	Day, Search string
}

type checkinVM struct {
	Title, Day, Search string
	Orders             []domain.Order
	SearchActive       bool
	DayPending, DayDone int
	PickSheet          *sheetVM
}

func (h *Handler) checkin(w http.ResponseWriter, r *http.Request) {
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	day := r.URL.Query().Get("day")
	if day == "" {
		day = domain.Days[0]
	}
	search := r.URL.Query().Get("search")
	pickID := r.URL.Query().Get("pick")
	display := FilterCheckinOrders(st.Orders, day, search)
	var pickSheet *sheetVM
	if pickID != "" {
		if pick := FindOrder(st.Orders, pickID); pick != nil && pick.Day == day {
			pickSheet = &sheetVM{O: pick, Day: day, Search: search}
		}
	}
	dp, dd := 0, 0
	for _, o := range st.Orders {
		if o.Day != day {
			continue
		}
		if o.CheckedIn {
			dd++
		} else {
			dp++
		}
	}
	vm := checkinVM{
		Title: "Check-In", Day: day, Search: search, Orders: display,
		SearchActive: strings.TrimSpace(search) != "",
		DayPending:   dp, DayDone: dd, PickSheet: pickSheet,
	}
	h.render(w, "checkin.html", vm)
}

func (h *Handler) checkinOrdersPartial(w http.ResponseWriter, r *http.Request) {
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	day := r.URL.Query().Get("day")
	if day == "" {
		day = domain.Days[0]
	}
	search := r.URL.Query().Get("search")
	display := FilterCheckinOrders(st.Orders, day, search)
	vm := struct {
		Orders       []domain.Order
		Day          string
		Search       string
		SearchActive bool
	}{display, day, search, strings.TrimSpace(search) != ""}
	h.render(w, "checkin_order_list_content", vm)
}

func (h *Handler) checkinSheetPartial(w http.ResponseWriter, r *http.Request) {
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id := r.URL.Query().Get("id")
	o := FindOrder(st.Orders, id)
	if o == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	day := r.URL.Query().Get("day")
	if day == "" {
		day = domain.Days[0]
	}
	search := r.URL.Query().Get("search")
	h.render(w, "sheetmount", sheetVM{O: o, Day: day, Search: search})
}

func (h *Handler) checkinClearSheet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte{})
}

func (h *Handler) checkinConfirm(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := r.FormValue("id")
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	now := time.Now().Format("15:04")
	changed := false
	for i := range st.Orders {
		if st.Orders[i].ID == id && !st.Orders[i].CheckedIn {
			st.Orders[i].CheckedIn = true
			st.Orders[i].CheckedInAt = now
			changed = true
			break
		}
	}
	if changed {
		if err := h.Store.SaveOrders(st.Orders); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		h.Hub.Notify()
	}
	day := r.FormValue("day")
	search := r.FormValue("search")
	display := FilterCheckinOrders(st.Orders, day, search)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Close sheet + refresh order list (OOB)
	_ = h.Tpl.ExecuteTemplate(w, "partial_checkin_after_confirm.html", struct {
		Orders       []domain.Order
		Day, Search  string
		SearchActive bool
	}{display, day, search, strings.TrimSpace(search) != ""})
}

type inventoryVM struct {
	Title, Day, Filter string
	Rows               []domain.Stats
	Shortfalls         int
}

func (h *Handler) inventory(w http.ResponseWriter, r *http.Request) {
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	day := r.URL.Query().Get("day")
	if day == "" {
		day = domain.Days[0]
	}
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "All"
	}
	rows := InventoryRows(st.Orders, st.Inv, day, filter)
	vm := inventoryVM{
		Title: "Inventory", Day: day, Filter: filter, Rows: rows,
		Shortfalls: ShortfallCount(rows),
	}
	h.render(w, "inventory.html", vm)
}

func (h *Handler) inventoryRowsPartial(w http.ResponseWriter, r *http.Request) {
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	day := r.URL.Query().Get("day")
	if day == "" {
		day = domain.Days[0]
	}
	filter := r.URL.Query().Get("filter")
	if filter == "" {
		filter = "All"
	}
	rows := InventoryRows(st.Orders, st.Inv, day, filter)
	vm := inventoryVM{Day: day, Filter: filter, Rows: rows, Shortfalls: ShortfallCount(rows)}
	h.render(w, "inventory_rows_inner", vm)
}

func (h *Handler) inventoryAdj(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	key := r.FormValue("key")
	delta, _ := strconv.Atoi(r.FormValue("delta"))
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if st.Inv == nil {
		st.Inv = domain.DefaultInv()
	}
	cur := st.Inv[key]
	nv := cur + delta
	if nv < 0 {
		nv = 0
	}
	st.Inv[key] = nv
	if err := h.Store.SaveInv(st.Inv); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.Hub.Notify()
	day := r.FormValue("day")
	filter := r.FormValue("filter")
	rows := InventoryRows(st.Orders, st.Inv, day, filter)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = h.Tpl.ExecuteTemplate(w, "partial_inventory_oob.html", inventoryVM{
		Day: day, Filter: filter, Rows: rows, Shortfalls: ShortfallCount(rows),
	})
}

type adminVM struct {
	Title, Toast string
	Orders       []domain.Order
	Inv          map[string]int
	NeedLogin    bool
	Form         adminForm
	ImportNote   string
	ImportOK     bool
}

type adminForm struct {
	Name, Phone, Day, Type, Size, Breed, Queen, Qty, Paid string
}

func defaultAdminForm() adminForm {
	return adminForm{
		Day: domain.Days[0], Type: "Package", Size: "3 lb",
		Breed: domain.Breeds[0], Queen: domain.Queens[0], Qty: "1", Paid: "N",
	}
}

func (h *Handler) adminGet(w http.ResponseWriter, r *http.Request) {
	if auth.AdminPIN() != "" && !auth.ValidAdmin(r) {
		h.render(w, "admin_login.html", struct{ Title string }{Title: "Admin login"})
		return
	}
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	toast := r.URL.Query().Get("toast")
	importNote := r.URL.Query().Get("import_note")
	importOK := r.URL.Query().Get("import_ok") != "0"
	vm := adminVM{
		Title: "Admin", Toast: toast, Orders: st.Orders, Inv: st.Inv,
		NeedLogin: false, Form: defaultAdminForm(),
		ImportNote: importNote, ImportOK: importOK,
	}
	h.render(w, "admin.html", vm)
}

func (h *Handler) adminLogin(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if auth.AdminPIN() != "" && r.FormValue("pin") != auth.AdminPIN() {
		http.Redirect(w, r, "/admin?toast=badpin", http.StatusSeeOther)
		return
	}
	auth.SetAdminCookie(w)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) adminLogout(w http.ResponseWriter, r *http.Request) {
	auth.ClearAdminCookie(w)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) adminAddOrder(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Redirect(w, r, "/admin?toast=noname", http.StatusSeeOther)
		return
	}
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	o := domain.Order{
		ID: strconv.FormatInt(time.Now().UnixMilli(), 10),
		Name: name, Phone: r.FormValue("phone"),
		Day: r.FormValue("day"), Type: r.FormValue("type"), Size: r.FormValue("size"),
		Breed: r.FormValue("breed"), Queen: r.FormValue("queen"),
		Qty: r.FormValue("qty"), Paid: r.FormValue("paid"),
		CheckedIn: false, CheckedInAt: "",
	}
	st.Orders = append(st.Orders, o)
	if err := h.Store.SaveOrders(st.Orders); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.Hub.Notify()
	http.Redirect(w, r, "/admin?toast=added", http.StatusSeeOther)
}

func (h *Handler) adminImportCSV(w http.ResponseWriter, r *http.Request) {
	redirectErr := func(msg string) {
		q := url.Values{}
		q.Set("import_ok", "0")
		q.Set("import_note", msg)
		http.Redirect(w, r, "/admin?"+q.Encode(), http.StatusSeeOther)
	}
	redirectOK := func(msg string) {
		q := url.Values{}
		q.Set("import_note", msg)
		http.Redirect(w, r, "/admin?"+q.Encode(), http.StatusSeeOther)
	}
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/") {
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			redirectErr("Import failed: could not read form.")
			return
		}
	} else {
		if err := r.ParseForm(); err != nil {
			redirectErr("Import failed: could not read form.")
			return
		}
	}
	var body io.Reader
	if f, _, err := r.FormFile("csv_file"); err == nil {
		defer f.Close()
		body = f
	} else if txt := strings.TrimSpace(r.FormValue("csv_text")); txt != "" {
		body = strings.NewReader(txt)
	} else {
		redirectErr("Choose a CSV file or paste CSV text.")
		return
	}
	st, err := h.Store.Load()
	if err != nil {
		redirectErr("Import failed: " + err.Error())
		return
	}
	merged, imp, err := domain.MergeOrdersFromCSV(body, st.Orders)
	if err != nil {
		redirectErr("Import failed: " + err.Error())
		return
	}
	if err := h.Store.SaveOrders(merged); err != nil {
		redirectErr("Import failed: " + err.Error())
		return
	}
	h.Hub.Notify()
	msg := fmt.Sprintf("Imported: %d new, %d updated.", imp.Inserted, imp.Updated)
	if len(imp.Errors) > 0 {
		msg += fmt.Sprintf(" Skipped %d row(s).", len(imp.Errors))
		if imp.Errors[0] != "" {
			msg += " Example: " + imp.Errors[0]
		}
	}
	redirectOK(msg)
}

func (h *Handler) adminSetInv(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	key := r.FormValue("key")
	v, _ := strconv.Atoi(r.FormValue("value"))
	if v < 0 {
		v = 0
	}
	st, err := h.Store.Load()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if st.Inv == nil {
		st.Inv = domain.DefaultInv()
	}
	st.Inv[key] = v
	if err := h.Store.SaveInv(st.Inv); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.Hub.Notify()
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) adminReset(w http.ResponseWriter, r *http.Request) {
	st := &store.AppState{Orders: nil, Inv: domain.DefaultInv()}
	if err := h.Store.SaveFull(st); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.Hub.Notify()
	http.Redirect(w, r, "/admin?toast=reset", http.StatusSeeOther)
}

func (h *Handler) sse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no flush", http.StatusInternalServerError)
		return
	}
	ch, unsub := h.Hub.Subscribe()
	defer unsub()
	// Initial ping so client connects
	fmt.Fprintf(w, ":ok\n\n")
	fl.Flush()
	tick := time.NewTicker(25 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
			fmt.Fprintf(w, ":keepalive\n\n")
			fl.Flush()
		case _, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: sync\ndata:\n\n")
			fl.Flush()
		}
	}
}

func (h *Handler) render(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Tpl.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
