package chart

import (
	"strings"
	"sync"
	"tuvi/internal/util"

	"github.com/ethereum/go-ethereum/log"
)

type CombineMethod int

const (
	_           CombineMethod = iota
	Conjunction               // Dong Cung
	Opposition                // Doi Cung
	Trine                     // Tam Hợp
)

type CombinationType int

const (
	SpecialEffect CombinationType = iota
	MainCombination
	LocTonCircle    // Vong Loc Ton
	ThaiTueCircle   // Vong Thai Tue
	TrangSinhCircle // Vong Trang Sinh
)

func (ct CombinationType) String() string {
	switch ct {
	case SpecialEffect:
		return "Bộ"
	case MainCombination:
		return "Thế"
	case LocTonCircle:
		return "Vòng Lộc Tồn"
	case ThaiTueCircle:
		return "Vòng Thái Tuế"
	case TrangSinhCircle:
		return "Vòng Tràng Sinh"
	default:
		return "Unknown Combination Type"
	}
}

type StarCombination struct {
	Name            string
	Stars           []Star
	EvalStars       []Star
	Methods         []CombineMethod
	CombinationType CombinationType
	EvaluateFn      EvaluateFn
}

type EvaluateFn func(got, want []Star, opts []any) bool

type StarCombinations []StarCombination

func (cm CombineMethod) String() string {
	switch cm {
	case Conjunction:
		return "Conjunction"
	case Opposition:
		return "Opposition"
	case Trine:
		return "Trine"
	default:
		return "Unknown Combine Method"
	}
}

func (sc StarCombination) String() string {
	return sc.CombinationType.String() + ": " + sc.Name
}

func (scs StarCombinations) String() string {
	combs := make([]string, len(scs))
	for i, comb := range scs {
		combs[i] = comb.String()
	}
	return strings.Join(combs, ", ")
}

// Evaluation functions for complex star matching
func matchSelfElementAndExalted(got, want []Star, opts []any) bool {
	var elm Element
	for _, opt := range opts {
		if e, ok := opt.(Element); ok {
			elm = e
			goto found
		}
	}
	return false

found:

	// Early return if no stars to check
	if len(got) == 0 || len(want) == 0 {
		return false
	}

	// Create a map for faster lookups of wanted stars
	wantMap := make(map[string]bool, len(want))
	for _, w := range want {
		wantMap[w.Name] = true
	}

	// Check matching stars directly without creating intermediate slice
	for _, g := range got {
		if wantMap[g.Name] && g.Element == elm && g.Status != nil && g.Status.IsExalted() {
			return true
		}
	}

	return false
}

func hasAny(a, b []Star, opts []any) bool {
	for i := range a {
		for j := range b {
			if a[i].Name == b[j].Name {
				return true
			}
		}
	}
	return false
}

func notHasAny(got, notWant []Star, _ []any) bool {
	for i := range got {
		for j := range notWant {
			if got[i].Name == notWant[j].Name {
				return false
			}
		}
	}
	return true
}

func contains(a, b []Star, opts []any) bool {
	eqCount := 0
	for i := range a {
		for j := range b {
			if a[i].Name == b[j].Name {
				eqCount++
			}
		}
	}
	return eqCount == len(b)
}

// All star combinations consolidated from combination_dict.go
var starCombinations = []StarCombination{
	// Major beneficial combinations
	{Name: "Song Lộc Triều Viên", Stars: []Star{LocTon, HoaLoc}, Methods: []CombineMethod{Trine}},
	{Name: "Tả Phù Hữu Bật", Stars: []Star{TaPhu, HuuBat}, Methods: []CombineMethod{Conjunction, Trine}},
	{Name: "Lộc Mã Giao Trì", Stars: []Star{LocTon, ThienMa}, Methods: []CombineMethod{Conjunction, Opposition}, EvalStars: []Star{LocTon}},
	{Name: "Cô Thần Quả Tú", Stars: []Star{CoThan, QuaTu}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{CoThan, QuaTu}, EvaluateFn: hasAny},
	{Name: "Ân Quang Thiên Quý", Stars: []Star{AnQuang, ThienQuy}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{AnQuang, ThienQuy}, EvaluateFn: hasAny},
	{Name: "Tam Thai Bát Tọa", Stars: []Star{TamThai, BatToa}, Methods: []CombineMethod{Trine, Conjunction, Opposition}, EvalStars: []Star{TamThai, BatToa}, EvaluateFn: hasAny},

	{Name: "VCD Địa không Đắc Địa hợp hành với mệnh", Stars: []Star{DiaKhong, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, DiaKhong}, EvaluateFn: matchSelfElementAndExalted},
	{Name: "Thiên phủ song hao", Stars: []Star{ThienPhu, TieuHao}, Methods: []CombineMethod{Opposition, Trine, Conjunction}, EvalStars: []Star{ThienPhu}},
	{Name: "Thiên phủ song hao", Stars: []Star{ThienPhu, DaiHao}, Methods: []CombineMethod{Conjunction, Trine, Opposition}, EvalStars: []Star{ThienPhu}},
	{Name: "VCD Địa kiếp Đắc Địa hợp hành với mệnh", Stars: []Star{DiaKiep, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, DiaKiep}, EvaluateFn: matchSelfElementAndExalted},
	{Name: "VCD Kình dương Đắc Địa hợp hành với mệnh", Stars: []Star{KinhDuong, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, KinhDuong}, EvaluateFn: matchSelfElementAndExalted},
	{Name: "VCD Đà la Đắc Địa hợp hành với mệnh", Stars: []Star{DaLa, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, DaLa}, EvaluateFn: matchSelfElementAndExalted},
	{Name: "VCD Linh tinh Đắc Địa hợp hành với mệnh", Stars: []Star{LinhTinh, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, LinhTinh}, EvaluateFn: matchSelfElementAndExalted},
	{Name: "VCD Hỏa tinh Đắc Địa hợp hành với mệnh", Stars: []Star{HoaTinh, Vcd}, Methods: []CombineMethod{Conjunction}, EvalStars: []Star{Vcd, HoaTinh}, EvaluateFn: matchSelfElementAndExalted},
	{Name: "VCD Đắc Nhị Không", Stars: []Star{Tuan, DiaKhong, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{Vcd}},
	{Name: "VCD Đắc Nhị Không", Stars: []Star{ThienKhong, DiaKhong, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{Vcd}},
	{Name: "VCD Đắc Nhị Không", Stars: []Star{ThienKhong, Tuan, Vcd}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{Vcd}},

	{Name: "Tang Môn Ngộ Hỏa", Stars: []Star{TangMon, HoaTinh}, Methods: []CombineMethod{Trine}, EvalStars: []Star{TangMon}},
	{Name: "Đào Hoa Ngộ Thiên Không", Stars: []Star{DaoHoa, ThienKhong}, Methods: []CombineMethod{Conjunction}},
	{Name: "Đào Hồng Hỉ", Stars: []Star{DaoHoa, HongLoan, ThienHi}, Methods: []CombineMethod{Conjunction, Trine}},
	{Name: "Kình Quyền Kỵ", Stars: []Star{KinhDuong, HoaQuyen, HoaKy}, Methods: []CombineMethod{Conjunction, Trine}},
	{Name: "Tam Hóa Liên Châu", Stars: []Star{HoaLoc, HoaQuyen, HoaKhoa}, Methods: []CombineMethod{Conjunction, Trine}},
	{Name: "Linh Xương Đà Vũ", Stars: []Star{LinhTinh, VanXuong, DaLa, VuKhuc}, Methods: []CombineMethod{Conjunction, Trine}},
	{Name: "Thiên Quan Thiên Phúc", Stars: []Star{ThienQuan, ThienPhuc}, Methods: []CombineMethod{Conjunction, Trine}},
	{Name: "Riêu Y", Stars: []Star{ThienRieu, ThienY}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{ThienRieu, ThienY}, EvaluateFn: hasAny},
	{Name: "Khốc Hư", Stars: []Star{ThienKhoc, ThienHu}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{ThienKhoc, ThienHu}, EvaluateFn: hasAny},
	{Name: "Không Kiếp", Stars: []Star{DiaKhong, DiaKiep}, Methods: []CombineMethod{Conjunction, Trine}},

	{Name: "VCD Đắc Tam Không", Stars: []Star{Vcd, ThienKhong, DiaKhong, Tuan}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{Vcd}},
	{Name: "Hỏa Linh Hình Việt", Stars: []Star{HoaTinh, LinhTinh, ThienHinh, ThienViet}, Methods: []CombineMethod{Conjunction, Trine}},
	{Name: "Tứ Đức", Stars: []Star{PhucDuc, ThienDuc, NguyetDuc}, Methods: []CombineMethod{Trine}},
	{Name: "Binh Hình Tướng Ấn", Stars: []Star{PhucBinh, ThienHinh, TuongQuan, QuocAn}, Methods: []CombineMethod{Conjunction, Trine}},

	{Name: "Phá Không Kiếp", Stars: []Star{PhaQuan, DiaKhong, DiaKhong}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{PhaQuan}},
	{Name: "Tham Linh Hỏa", Stars: []Star{ThamLang, LinhTinh}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{ThamLang}},
	{Name: "Tham Linh Hỏa", Stars: []Star{ThamLang, HoaTinh}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{ThamLang}},

	// Conjunction Only
	{Name: "Tham Đà", Stars: []Star{ThamLang, DaLa}, Methods: []CombineMethod{Conjunction}},
	{Name: "Khúc Xương Ngộ Kỵ", Stars: []Star{VanKhuc, HoaKy}, Methods: []CombineMethod{Conjunction}},
	{Name: "Khúc Xương Ngộ Kỵ", Stars: []Star{VanXuong, HoaKy}, Methods: []CombineMethod{Conjunction}},

	{Name: "Tử Vi Gặp Triệt", Stars: []Star{TuVi, Triet}, Methods: []CombineMethod{Conjunction}},

	{Name: "Tướng Triệt", Stars: []Star{TuongQuan, Triet}, Methods: []CombineMethod{Conjunction}},
	{Name: "Tướng Triệt", Stars: []Star{ThienTuong, Triet}, Methods: []CombineMethod{Conjunction}},
	{Name: "Lưỡng tướng", Stars: []Star{ThienTuong, TuongQuan}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{ThienTuong, TuongQuan}, EvaluateFn: hasAny},
	{Name: "Lưỡng Khúc", Stars: []Star{VanKhuc, VuKhuc}, Methods: []CombineMethod{Conjunction, Trine}, EvalStars: []Star{VanKhuc, VuKhuc}, EvaluateFn: hasAny},

	{Name: "Mã Ngộ Không Vong", Stars: []Star{ThienMa, Tuan}, Methods: []CombineMethod{Conjunction}},
	{Name: "Mã Ngộ Triệt", Stars: []Star{ThienMa, Triet}, Methods: []CombineMethod{Conjunction}},
	{Name: "Mã Ngộ Lâm Quan", Stars: []Star{ThienMa, LamQuan}, Methods: []CombineMethod{Conjunction}},

	{Name: "Phủ Phùng Không Xứ", Stars: []Star{ThienPhu, Tuan}, Methods: []CombineMethod{Conjunction}},
	{Name: "Phủ Phùng Không Xứ", Stars: []Star{ThienPhu, DiaKhong}, Methods: []CombineMethod{Conjunction}},
	{Name: "Phủ Phùng Không Xứ", Stars: []Star{ThienPhu, ThienKhong}, Methods: []CombineMethod{Conjunction}},

	{Name: "Mã Ngộ Không Vong", Stars: []Star{ThienMa, DiaKhong}, Methods: []CombineMethod{Conjunction}},
	{Name: "Mã Ngộ Không Vong", Stars: []Star{ThienMa, Tuan}, Methods: []CombineMethod{Conjunction}},
	{Name: "Mã Ngộ Không Vong", Stars: []Star{ThienMa, ThienKhong}, Methods: []CombineMethod{Conjunction}},
	{Name: "Mã Ngộ Trường Sinh", Stars: []Star{ThienMa, TruongSinh}, Methods: []CombineMethod{Conjunction}},
	{Name: "Mã Khốc Khách", Stars: []Star{ThienMa, ThienKhoc, DieuKhach}, Methods: []CombineMethod{Conjunction}},

	{Name: "Tứ linh cái long hổ phượng", Stars: []Star{ThanhLong, HoaCai, LongTri, PhuongCac}, Methods: []CombineMethod{Conjunction, Trine}},

	{Name: "Thai Phục Vượng Tướng", Stars: []Star{Thai, PhucBinh, DeVuong, ThienTuong}, Methods: []CombineMethod{Opposition}},
	{Name: "Thai Phục Vượng Tướng", Stars: []Star{Thai, PhucBinh, DeVuong, TuongQuan}, Methods: []CombineMethod{Opposition}},
	{Name: "Hồng Không Cô Quả", Stars: []Star{HongLoan, ThienKhong, CoThan, QuaTu}, Methods: []CombineMethod{Opposition, Trine}},
	{Name: "Song Hao", Stars: []Star{DaiHao, TieuHao}, Methods: []CombineMethod{Opposition, Trine}, EvalStars: []Star{DaiHao, TieuHao}, EvaluateFn: hasAny},
	{Name: "Thai Phụ Phong Cáo", Stars: []Star{ThaiPhu, PhongCao}, Methods: []CombineMethod{Opposition, Trine}, EvalStars: []Star{ThaiPhu, PhongCao}, EvaluateFn: hasAny},

	// Major star pattern combinations
	{Name: "Cơ Cự Đồng", Stars: []Star{ThienCo, CuMon, ThienDong}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
	{Name: "Cự Nhật", Stars: []Star{CuMon, ThaiDuong}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
	{Name: "Sát Phá Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang}, Methods: []CombineMethod{Trine}, EvalStars: []Star{VuKhuc, LiemTrinh, TuVi}, EvaluateFn: notHasAny, CombinationType: MainCombination},
	{Name: "Đào Hồng Sát Phá Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang, DaoHoa}, Methods: []CombineMethod{Trine}, EvalStars: []Star{VuKhuc, LiemTrinh, TuVi}, EvaluateFn: notHasAny, CombinationType: MainCombination},
	{Name: "Sát Phá Liêm Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang, LiemTrinh}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
	{Name: "Đào Hồng Sát Phá Liêm Tham", Stars: []Star{ThatSat, PhaQuan, ThamLang, LiemTrinh, DaoHoa}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
	{Name: "Phủ Tướng Triều Viên", Stars: []Star{ThienTuong, ThienPhu}, Methods: []CombineMethod{Trine}, EvalStars: []Star{TuVi, VuKhuc, LiemTrinh}, EvaluateFn: notHasAny, CombinationType: MainCombination},
	{Name: "Âm Dương Lương", Stars: []Star{ThaiDuong, ThaiAm, ThienLuong}, Methods: []CombineMethod{Trine}, CombinationType: MainCombination},
	{Name: "Tử Phủ Vũ Tướng", Stars: []Star{TuVi, ThienPhu, VuKhuc, ThienTuong}, Methods: []CombineMethod{Trine, Conjunction}, CombinationType: MainCombination},
	{Name: "Cơ Nguyệt Đồng Lương", Stars: []Star{ThienCo, ThaiAm, ThienDong, ThienLuong}, Methods: []CombineMethod{Trine, Conjunction}, CombinationType: MainCombination},

	// Circle combinations for timing analysis
	{Name: "Lộc Tồn", Stars: []Star{LocTon}, Methods: []CombineMethod{Trine}, CombinationType: LocTonCircle},
	{Name: "Thái Tuế", Stars: []Star{ThaiTue, BachHo, QuanPhu_}, Methods: []CombineMethod{Trine}, CombinationType: ThaiTueCircle},
	{Name: "Âm Long Trực", Stars: []Star{ThieuAm, LongDuc, TrucPhu}, Methods: []CombineMethod{Trine}, CombinationType: ThaiTueCircle},
	{Name: "Đào Không Sát", Stars: []Star{DaoHoa, ThienKhong, KiepSat}, Methods: []CombineMethod{Trine}, CombinationType: ThaiTueCircle},
	{Name: "Tang Tuế Điếu", Stars: []Star{TangMon, TuePha, DieuKhach}, Methods: []CombineMethod{Trine}, CombinationType: ThaiTueCircle},
	{Name: "Sinh Vượng Mộ", Stars: []Star{TruongSinh, DeVuong, Mo}, Methods: []CombineMethod{Trine}, CombinationType: TrangSinhCircle},
	{Name: "Mộc Suy Tuyệt", Stars: []Star{MocDuc, Suy, Tuyet}, Methods: []CombineMethod{Trine}, CombinationType: TrangSinhCircle},
	{Name: "Thai Đới Bệnh", Stars: []Star{Thai, QuanDoi, Benh}, Methods: []CombineMethod{Trine}, CombinationType: TrangSinhCircle},
	{Name: "Lâm Dưỡng Tử", Stars: []Star{LamQuan, Duong, Tu}, Methods: []CombineMethod{Trine}, CombinationType: TrangSinhCircle},
}

// GroupCombinationsByType groups star combinations by their type
func GroupCombinationsByType(combinations []StarCombination) map[CombinationType][]StarCombination {
	grouped := make(map[CombinationType][]StarCombination)
	for _, comb := range combinations {
		grouped[comb.CombinationType] = append(grouped[comb.CombinationType], comb)
	}
	return grouped
}

// FindCombinations analyzes star patterns and returns matching combinations
func FindCombinations(opts []any, mainStars, opposingStars, supportingStars []Star) []StarCombination {
	trineStars := append(mainStars, supportingStars...)

	foundCh := make(chan StarCombination, len(starCombinations))
	var wg sync.WaitGroup

	for _, comb := range starCombinations {
		wg.Add(1)
		go func(comb StarCombination) {
			defer wg.Done()

			for _, method := range comb.Methods {
				var starIds []Star
				switch method {
				case Conjunction:
					starIds = mainStars
				case Opposition:
					starIds = opposingStars
				case Trine:
					starIds = trineStars
				default:
					continue
				}

				log.Trace("Checking combination", "combination", comb, "main stars", Stars(mainStars), "opposing stars", Stars(opposingStars), "supporting stars", Stars(supportingStars), "stars", Stars(starIds))

				allCombinations := util.Combine(starIds, len(comb.Stars))
				if util.Match(allCombinations, comb.Stars, opts, contains) {
					log.Trace("Found combination", "combination", comb, "stars", starIds)
					// Check if all required stars are present
					if len(comb.EvalStars) > 0 {
						// Evaluate against main stars
						if comb.EvaluateFn != nil && !comb.EvaluateFn(mainStars, comb.EvalStars, opts) {
							continue // Skip this method if required stars are not present
						} else if comb.EvaluateFn == nil && !contains(mainStars, comb.EvalStars, opts) {
							continue // Skip if default has not been met
						}
					}
					foundCh <- comb
					break // Found a match; exit method loop to avoid duplicates
				}
			}
		}(comb)
	}

	wg.Wait()
	close(foundCh)

	var foundCombs []StarCombination
	for comb := range foundCh {
		foundCombs = append(foundCombs, comb)
	}

	if len(foundCombs) == 0 {
		return nil
	}
	return foundCombs
}
