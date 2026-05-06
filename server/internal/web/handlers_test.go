package web

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"bee-happy/server/internal/domain"
	"bee-happy/server/internal/sse"
	"bee-happy/server/internal/store"
)

// noRedirectClient returns the first response (e.g. 303 See Other) without following Location.
var noRedirectClient = &http.Client{
	CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

func newTestHandler(t *testing.T) (http.Handler, *store.Store, func()) {
	t.Helper()
	dir := t.TempDir()
	db := filepath.Join(dir, "test.db")
	st, err := store.Open(db)
	if err != nil {
		t.Fatal(err)
	}
	h, err := NewHandler(st, sse.NewHub())
	if err != nil {
		st.Close()
		t.Fatal(err)
	}
	cleanup := func() { st.Close() }
	return h.Routes(), st, cleanup
}

func drain(res *http.Response) {
	io.Copy(io.Discard, res.Body)
	res.Body.Close()
}

func assertCheckinActiveDayTab(t *testing.T, body, wantDay string) {
	t.Helper()
	if !strings.Contains(body, "Station 1 · Check-In") {
		t.Fatal("expected Station 1 check-in title")
	}
	if c := strings.Count(body, `class="tab-on"`); c != 1 {
		t.Fatalf("want exactly one active day tab, got %d", c)
	}
	i := strings.Index(body, `class="tab-on"`)
	if i < 0 {
		t.Fatal("missing tab-on")
	}
	rest := body[i:]
	k := strings.Index(rest, "</a>")
	if k < 0 {
		t.Fatal("malformed day tab markup")
	}
	tab := rest[:k+4]
	if !strings.Contains(tab, ">"+wantDay+"</a>") {
		t.Fatalf("active tab should be %q, got: %s", wantDay, tab)
	}
}

// TestStation1_SelectEachDay_ThenHome simulates Station 1: open each delivery day tab, then return home.
// Results are recorded with t.Log for each step and a short summary at the end.
func TestStation1_SelectEachDay_ThenHome(t *testing.T) {
	h, _, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	type stepResult struct {
		Label  string
		URL    string
		Status int
	}
	var recorded []stepResult

	for _, day := range domain.Days {
		t.Run("checkin "+day, func(t *testing.T) {
			u := srv.URL + "/checkin?day=" + url.QueryEscape(day)
			res, err := http.Get(u)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			recorded = append(recorded, stepResult{Label: "checkin", URL: u, Status: res.StatusCode})
			if res.StatusCode != http.StatusOK {
				t.Fatalf("%s: status %d body: %s", u, res.StatusCode, string(body))
			}
			assertCheckinActiveDayTab(t, string(body), day)
			t.Logf("check-in %q: HTTP %d, active tab matches", day, res.StatusCode)
		})
	}

	res, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	recorded = append(recorded, stepResult{Label: "home", URL: srv.URL + "/", Status: res.StatusCode})
	if res.StatusCode != http.StatusOK {
		t.Fatalf("home: status %d body: %s", res.StatusCode, string(body))
	}
	homeBody := string(body)
	if !strings.Contains(homeBody, "Bee Delivery Day") {
		t.Fatal("home: missing title")
	}
	if !strings.Contains(homeBody, "Station 1") {
		t.Fatal("home: missing Station 1 link")
	}
	t.Logf("home: HTTP %d, title and Station 1 present", res.StatusCode)

	t.Log("Recorded flow (Station 1 → Day 1, Day 2, Day 3 → Home):")
	for _, r := range recorded {
		t.Logf("  %-8s %3d  %s", r.Label, r.Status, r.URL)
	}
}

func TestGET_StaticHtmx_OK(t *testing.T) {
	h, _, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	for _, path := range []string{"/static/htmx.min.js", "/static/htmx-sse.js"} {
		res, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("%s: %d", path, res.StatusCode)
		}
		if len(body) < 100 {
			t.Fatalf("%s: body too small (%d bytes)", path, len(body))
		}
		ct := res.Header.Get("Content-Type")
		if !strings.Contains(ct, "javascript") && !strings.Contains(ct, "text/plain") {
			t.Logf("content-type %q (ok if server defaults)", ct)
		}
	}
}

func TestGET_CorePages_OK(t *testing.T) {
	h, _, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	for _, path := range []string{"/", "/checkin", "/inventory", "/admin"} {
		t.Run(path, func(t *testing.T) {
			res, err := http.Get(srv.URL + path)
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode != http.StatusOK {
				t.Fatalf("%s: %d: %s", path, res.StatusCode, string(body))
			}
			if path == "/" && !strings.Contains(string(body), "Bee Delivery Day") {
				t.Fatal("home page missing title")
			}
		})
	}
}

func TestGET_Checkin_EmptyDay_OK(t *testing.T) {
	h, _, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	day := domain.Days[2]
	res, err := http.Get(srv.URL + "/checkin?day=" + url.QueryEscape(day))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("checkin full page %d: %s", res.StatusCode, string(body))
	}
	if !strings.Contains(string(body), "No orders found") {
		t.Fatal("expected empty-state copy on check-in page")
	}
	u := srv.URL + "/checkin/partials/orders?day=" + url.QueryEscape(day) + "&search="
	res2, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	body2, _ := io.ReadAll(res2.Body)
	res2.Body.Close()
	if res2.StatusCode != http.StatusOK {
		t.Fatalf("orders partial %d: %s", res2.StatusCode, string(body2))
	}
}

func TestGET_CheckinOrdersPartial_OK(t *testing.T) {
	h, _, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	u := srv.URL + "/checkin/partials/orders?day=" + url.QueryEscape(domain.Days[0]) + "&search="
	res, err := http.Get(u)
	if err != nil {
		t.Fatal(err)
	}
	defer drain(res)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d", res.StatusCode)
	}
}

func TestPOST_AdminImportCSV_Merge(t *testing.T) {
	t.Setenv("BEE_ADMIN_PIN", "")
	t.Setenv("BEE_SESSION_SECRET", "test-secret-for-handlers-test")

	h, st, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	csv := "id,name,phone,day,type,size,breed,queen,qty,paid,checked_in,checked_in_at\n" +
		"imp1,CSV User,,Day 2,Package,3 lb,Italian,Marked,1,N,false,\n"
	buf := &bytes.Buffer{}
	mp := multipart.NewWriter(buf)
	_ = mp.WriteField("csv_text", csv)
	if err := mp.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/admin/import-csv", buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mp.FormDataContentType())
	res, err := noRedirectClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	drain(res)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("import want 303 got %d", res.StatusCode)
	}
	loaded, err := st.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Orders) != 1 || loaded.Orders[0].ID != "imp1" || loaded.Orders[0].Day != domain.Days[1] {
		t.Fatalf("unexpected orders: %+v", loaded.Orders)
	}
}

func TestPOST_AdminOrder_CheckinConfirm_InventoryAdj(t *testing.T) {
	t.Setenv("BEE_ADMIN_PIN", "")
	t.Setenv("BEE_SESSION_SECRET", "test-secret-for-handlers-test")

	h, st, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	form := url.Values{}
	form.Set("name", "Test Customer")
	form.Set("phone", "555-1212")
	form.Set("day", domain.Days[0])
	form.Set("type", "Package")
	form.Set("size", "3 lb")
	form.Set("breed", domain.Breeds[0])
	form.Set("queen", domain.Queens[0])
	form.Set("qty", "1")
	form.Set("paid", "N")

	res, err := noRedirectClient.PostForm(srv.URL+"/admin/order", form)
	if err != nil {
		t.Fatal(err)
	}
	drain(res)
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("admin order want 303 got %d", res.StatusCode)
	}

	loaded, err := st.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Orders) != 1 {
		t.Fatalf("orders len %d", len(loaded.Orders))
	}
	id := loaded.Orders[0].ID
	if loaded.Orders[0].CheckedIn {
		t.Fatal("new order should not be checked in")
	}

	confirm := url.Values{}
	confirm.Set("id", id)
	confirm.Set("day", domain.Days[0])
	confirm.Set("search", "")
	res, err = noRedirectClient.PostForm(srv.URL+"/checkin/confirm", confirm)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("confirm %d: %s", res.StatusCode, string(body))
	}
	if !strings.Contains(string(body), `id="order-list"`) || !strings.Contains(string(body), "hx-swap-oob") {
		t.Log("body:", string(body))
		t.Fatal("confirm response should OOB-update #order-list")
	}

	loaded, err = st.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Orders[0].CheckedIn {
		t.Fatal("order should be checked in after confirm")
	}

	k := domain.PKey("Package", "3 lb", domain.Breeds[0], domain.Queens[0], domain.Days[0])
	adj := url.Values{}
	adj.Set("key", k)
	adj.Set("delta", "5")
	adj.Set("day", domain.Days[0])
	adj.Set("filter", "All")
	res, err = noRedirectClient.PostForm(srv.URL+"/inventory/adj", adj)
	if err != nil {
		t.Fatal(err)
	}
	body, _ = io.ReadAll(res.Body)
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("inv adj %d: %s", res.StatusCode, string(body))
	}
	if !strings.Contains(string(body), `id="inv-rows-inner"`) {
		t.Fatal("inventory OOB should include #inv-rows-inner")
	}

	loaded, err = st.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Inv[k] != 5 {
		t.Fatalf("inv[%s] want 5 got %d", k, loaded.Inv[k])
	}
}

func TestPOST_AdminMutations_401_WhenPINSet(t *testing.T) {
	t.Setenv("BEE_ADMIN_PIN", "secret123")
	t.Setenv("BEE_SESSION_SECRET", "test-secret-pin-case")

	h, _, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	form := url.Values{}
	form.Set("name", "X")
	form.Set("day", domain.Days[0])
	form.Set("type", "Package")
	form.Set("size", "3 lb")
	form.Set("breed", domain.Breeds[0])
	form.Set("queen", domain.Queens[0])
	form.Set("qty", "1")
	form.Set("paid", "N")

	res, err := noRedirectClient.PostForm(srv.URL+"/admin/order", form)
	if err != nil {
		t.Fatal(err)
	}
	drain(res)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("want 401 without cookie, got %d", res.StatusCode)
	}
}

func TestGET_Events_SSE_Headers(t *testing.T) {
	h, _, cleanup := newTestHandler(t)
	defer cleanup()
	srv := httptest.NewServer(h)
	defer srv.Close()

	ctx := http.DefaultClient
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/events", nil)
	res, err := ctx.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("sse %d", res.StatusCode)
	}
	ct := res.Header.Get("Content-Type")
	if !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("content-type: %q", ct)
	}
	buf := make([]byte, 64)
	_, _ = res.Body.Read(buf)
	if !strings.Contains(string(buf), ":ok") {
		t.Logf("first chunk: %q", string(buf))
	}
}
