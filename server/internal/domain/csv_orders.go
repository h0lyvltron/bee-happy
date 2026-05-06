package domain

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// ImportStats summarizes a CSV merge into existing orders.
type ImportStats struct {
	Inserted int
	Updated  int
	Errors   []string
}

// MergeOrdersFromCSV parses a CSV and merges rows into existing orders by id.
// Rules:
//   - Rows are matched by non-empty id; new rows may omit id (a new id is generated).
//   - Empty cells mean "leave existing value" (no clobber). New rows use defaults for missing fields.
//   - Orders not mentioned in the file are unchanged.
//   - Re-importing the same file is idempotent when ids are stable.
func MergeOrdersFromCSV(r io.Reader, existing []Order) ([]Order, ImportStats, error) {
	var st ImportStats
	br := bufio.NewReader(r)
	if b, err := br.Peek(3); err == nil && len(b) == 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		_, _ = br.Discard(3)
	}
	cr := csv.NewReader(br)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	header, err := cr.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, st, errors.New("csv: empty or missing header row")
		}
		return nil, st, err
	}
	idx := map[string]int{}
	for i, h := range header {
		k := strings.ToLower(strings.TrimSpace(h))
		if k == "" {
			continue
		}
		idx[k] = i
	}
	if len(idx) == 0 {
		return nil, st, errors.New("csv: missing or empty header row")
	}
	if _, ok := idx["name"]; !ok {
		return nil, st, errors.New("csv: required column \"name\" missing")
	}
	if _, ok := idx["day"]; !ok {
		return nil, st, errors.New("csv: required column \"day\" missing")
	}

	out := append([]Order(nil), existing...)
	byID := make(map[string]int, len(out))
	for i := range out {
		id := strings.TrimSpace(out[i].ID)
		if id != "" {
			byID[id] = i
		}
	}

	newSeq := 0
	baseID := time.Now().UnixNano()

	line := 1 // header
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, st, err
		}
		line++
		row := rowMap(idx, rec)
		id := strings.TrimSpace(row["id"])
		name := strings.TrimSpace(row["name"])
		day := strings.TrimSpace(row["day"])

		if id != "" {
			if j, ok := byID[id]; ok {
				prev := out[j]
				next := mergeOrder(out[j], row, idx)
				if err := validateOrderFields(next); err != nil {
					st.Errors = append(st.Errors, fmt.Sprintf("line %d: %v", line, err))
					continue
				}
				if prev != next {
					out[j] = next
					st.Updated++
				}
				continue
			}
			if name == "" || day == "" {
				st.Errors = append(st.Errors, fmt.Sprintf("line %d: unknown id %q requires name and day for a new order", line, id))
				continue
			}
			if !validDay(day) {
				st.Errors = append(st.Errors, fmt.Sprintf("line %d: invalid day %q (use Day 1, Day 2, or Day 3)", line, day))
				continue
			}
			o := newOrderFromRow(id, row, idx)
			if err := validateOrderFields(o); err != nil {
				st.Errors = append(st.Errors, fmt.Sprintf("line %d: %v", line, err))
				continue
			}
			out = append(out, o)
			byID[id] = len(out) - 1
			st.Inserted++
			continue
		}

		if name == "" || day == "" {
			st.Errors = append(st.Errors, fmt.Sprintf("line %d: name and day required when id is empty", line))
			continue
		}
		if !validDay(day) {
			st.Errors = append(st.Errors, fmt.Sprintf("line %d: invalid day %q (use Day 1, Day 2, or Day 3)", line, day))
			continue
		}
		newID := fmt.Sprintf("csv-%d-%05d", baseID, newSeq)
		newSeq++
		o := newOrderFromRow(newID, row, idx)
		if err := validateOrderFields(o); err != nil {
			st.Errors = append(st.Errors, fmt.Sprintf("line %d: %v", line, err))
			continue
		}
		out = append(out, o)
		byID[newID] = len(out) - 1
		st.Inserted++
	}
	return out, st, nil
}

func rowMap(idx map[string]int, rec []string) map[string]string {
	m := make(map[string]string, len(idx))
	for k, i := range idx {
		if i < len(rec) {
			m[k] = rec[i]
		} else {
			m[k] = ""
		}
	}
	return m
}

func validDay(d string) bool {
	for _, x := range Days {
		if x == d {
			return true
		}
	}
	return false
}

func mergeOrder(cur Order, row map[string]string, cols map[string]int) Order {
	o := cur
	if present(cols, "name") {
		if v := strings.TrimSpace(row["name"]); v != "" {
			o.Name = v
		}
	}
	if present(cols, "phone") {
		if v := strings.TrimSpace(row["phone"]); v != "" {
			o.Phone = v
		}
	}
	if present(cols, "day") {
		if v := strings.TrimSpace(row["day"]); v != "" {
			o.Day = v
		}
	}
	if present(cols, "type") {
		if v := strings.TrimSpace(row["type"]); v != "" {
			o.Type = v
		}
	}
	if present(cols, "size") {
		if v := strings.TrimSpace(row["size"]); v != "" {
			o.Size = v
		}
	}
	if present(cols, "breed") {
		if v := strings.TrimSpace(row["breed"]); v != "" {
			o.Breed = v
		}
	}
	if present(cols, "queen") {
		if v := strings.TrimSpace(row["queen"]); v != "" {
			o.Queen = v
		}
	}
	if present(cols, "qty") {
		if v := strings.TrimSpace(row["qty"]); v != "" {
			o.Qty = v
		}
	}
	if present(cols, "paid") {
		if v := strings.TrimSpace(row["paid"]); v != "" {
			o.Paid = v
		}
	}
	if present(cols, "checked_in") {
		if v := strings.TrimSpace(row["checked_in"]); v != "" {
			o.CheckedIn = parseBoolLoose(v)
		}
	}
	if present(cols, "checked_in_at") {
		if v := strings.TrimSpace(row["checked_in_at"]); v != "" {
			o.CheckedInAt = v
		}
	}
	if o.Type == "Nuc" {
		o.Size = "N/A"
	}
	return o
}

func newOrderFromRow(id string, row map[string]string, cols map[string]int) Order {
	o := Order{
		ID:          id,
		Name:        strings.TrimSpace(row["name"]),
		Phone:       strings.TrimSpace(row["phone"]),
		Day:         strings.TrimSpace(row["day"]),
		Type:        "Package",
		Size:        Sizes[0],
		Breed:       Breeds[0],
		Queen:       Queens[0],
		Qty:         "1",
		Paid:        "N",
		CheckedIn:   false,
		CheckedInAt: "",
	}
	if present(cols, "phone") {
		o.Phone = strings.TrimSpace(row["phone"])
	}
	if present(cols, "type") {
		if v := strings.TrimSpace(row["type"]); v != "" {
			o.Type = v
		}
	}
	if present(cols, "size") {
		if v := strings.TrimSpace(row["size"]); v != "" {
			o.Size = v
		}
	}
	if present(cols, "breed") {
		if v := strings.TrimSpace(row["breed"]); v != "" {
			o.Breed = v
		}
	}
	if present(cols, "queen") {
		if v := strings.TrimSpace(row["queen"]); v != "" {
			o.Queen = v
		}
	}
	if present(cols, "qty") {
		if v := strings.TrimSpace(row["qty"]); v != "" {
			o.Qty = v
		}
	}
	if present(cols, "paid") {
		if v := strings.TrimSpace(row["paid"]); v != "" {
			o.Paid = v
		}
	}
	if present(cols, "checked_in") {
		if v := strings.TrimSpace(row["checked_in"]); v != "" {
			o.CheckedIn = parseBoolLoose(v)
		}
	}
	if present(cols, "checked_in_at") {
		if v := strings.TrimSpace(row["checked_in_at"]); v != "" {
			o.CheckedInAt = v
		}
	}
	if o.Type == "Nuc" {
		o.Size = "N/A"
	}
	return o
}

func present(cols map[string]int, name string) bool {
	_, ok := cols[name]
	return ok
}

func parseBoolLoose(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "y", "yes", "true", "1", "t":
		return true
	default:
		return false
	}
}

func validateOrderFields(o Order) error {
	if o.Type != "Package" && o.Type != "Nuc" {
		return fmt.Errorf("invalid type %q (Package or Nuc)", o.Type)
	}
	if o.Type == "Package" {
		if !containsString(Sizes, o.Size) {
			return fmt.Errorf("invalid package size %q", o.Size)
		}
	} else if o.Size != "N/A" {
		return fmt.Errorf("nuc size must be N/A, got %q", o.Size)
	}
	if !containsString(Breeds, o.Breed) {
		return fmt.Errorf("invalid breed %q", o.Breed)
	}
	if !containsString(Queens, o.Queen) {
		return fmt.Errorf("invalid queen %q", o.Queen)
	}
	if o.Paid != "Y" && o.Paid != "N" {
		return fmt.Errorf("invalid paid %q (Y or N)", o.Paid)
	}
	if !validDay(o.Day) {
		return fmt.Errorf("invalid day %q", o.Day)
	}
	return nil
}

func containsString(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
