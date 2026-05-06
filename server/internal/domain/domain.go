package domain

const (
	KeyOrders = "bee-app-orders-v1"
	KeyInv    = "bee-app-inv-v1"
)

var (
	Breeds = []string{"Saskatraz", "Italian", "Carniolan", "Golden West", "Caucasian"}
	Queens = []string{"Marked", "Unmarked"}
	Sizes  = []string{"3 lb", "4 lb"}
	Days   = []string{"Day 1", "Day 2", "Day 3"}
)

func PKey(typ, size, breed, queen, day string) string {
	return typ + "||" + size + "||" + breed + "||" + queen + "||" + day
}

func DefaultInv() map[string]int {
	inv := make(map[string]int)
	for _, day := range Days {
		for _, size := range Sizes {
			for _, breed := range Breeds {
				for _, queen := range Queens {
					inv[PKey("Package", size, breed, queen, day)] = 0
				}
			}
		}
		for _, breed := range Breeds {
			for _, queen := range Queens {
				inv[PKey("Nuc", "N/A", breed, queen, day)] = 0
			}
		}
	}
	return inv
}

type Stats struct {
	Key                                        string
	Type, Size, Breed, Queen                  string
	Stock, Ordered, Done, Pending, Net       int
	CurrStock                                 int
}

func ParseQty(q string) int {
	n := 0
	for _, c := range q {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	if n < 1 {
		return 1
	}
	return n
}

func GetStats(orders []Order, inv map[string]int, typ, size, breed, queen, dayLabel string) Stats {
	k := PKey(typ, size, breed, queen, dayLabel)
	stock := inv[k]
	ordered := 0
	done := 0
	for _, o := range orders {
		if o.Day != dayLabel || o.Type != typ || o.Size != size || o.Breed != breed || o.Queen != queen {
			continue
		}
		q := ParseQty(o.Qty)
		ordered += q
		if o.CheckedIn {
			done += q
		}
	}
	pending := ordered - done
	currStock := stock - done
	net := currStock - pending
	return Stats{
		Key: k, Stock: stock, Ordered: ordered, Done: done, Pending: pending,
		CurrStock: currStock, Net: net,
		Type: typ, Size: size, Breed: breed, Queen: queen,
	}
}

type Order struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Day          string `json:"day"`
	Type         string `json:"type"`
	Size         string `json:"size"`
	Breed        string `json:"breed"`
	Queen        string `json:"queen"`
	Qty          string `json:"qty"`
	Paid         string `json:"paid"`
	CheckedIn    bool   `json:"checkedIn"`
	CheckedInAt  string `json:"checkedInAt"`
}

func MergeInv(base map[string]int, patch map[string]int) map[string]int {
	out := make(map[string]int)
	for k, v := range base {
		out[k] = v
	}
	for k, v := range patch {
		out[k] = v
	}
	return out
}
