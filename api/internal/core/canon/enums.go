package canon

// Element is one of the Five Elements (Ngũ Hành).
type Element uint8

const (
	ElementUnknown Element = iota // not yet derived
	ElementMetal                  // Kim
	ElementWood                   // Mộc
	ElementWater                  // Thủy
	ElementFire                   // Hỏa
	ElementEarth                  // Thổ
)

// Polarity is Yin/Yang (Âm/Dương).
type Polarity uint8

const (
	Yang Polarity = iota // Dương
	Yin                  // Âm
)

// PalaceRole is one of the 12 cung, in canonical order from Mệnh.
type PalaceRole uint8

const (
	RoleSelf     PalaceRole = iota // Mệnh
	RoleSiblings                   // Huynh Đệ
	RoleSpouse                     // Phu Thê
	RoleChildren                   // Tử Tức
	RoleWealth                     // Tài Bạch
	RoleHealth                     // Tật Ách
	RoleTravel                     // Thiên Di
	RoleFriends                    // Nô Bộc
	RoleCareer                     // Quan Lộc
	RoleProperty                   // Điền Trạch
	RoleFortune                    // Phúc Đức
	RoleParents                    // Phụ Mẫu
)

// RoleCount is the number of palaces.
const RoleCount = 12

// StarKind groups stars by gross category (chính/phụ/cát/sát).
type StarKind uint8

const (
	StarKindUnknown StarKind = iota // not categorised
	StarMajor                       // chính tinh
	StarAssist                      // phụ tinh
	StarBenefic                     // cát tinh
	StarMalefic                     // sát tinh
	StarMisc                        // tạp tinh (miscellaneous)
)

// Brightness is a star's positional độ sáng (đắc địa) level. It is a fixed
// property of (convention, star, branch) — never altered by role/time/markers.
type Brightness uint8

const (
	BrightnessInvalid Brightness = iota // table hole — must never resolve (bug guard)
	BrightnessNone                      // star has no brightness concept
	BrightnessMieu                      // Miếu (M)
	BrightnessVuong                     // Vượng (V)
	BrightnessDac                       // Đắc (Đ)
	BrightnessBinh                      // Bình (B)
	BrightnessHam                       // Hãm (H)
)

// BrightnessRuleKind records how a brightness table was derived (provenance only;
// the resolved table is always materialized — the kind never drives runtime logic).
type BrightnessRuleKind uint8

const (
	BrightnessRuleNone BrightnessRuleKind = iota
	BrightnessRuleFixedBranchTable
	BrightnessRuleSolarArc // explainable day arc — Thái Dương
	BrightnessRuleLunarArc // explainable night arc — Thái Âm
)

// Transform is one of the Tứ Hóa.
type Transform uint8

const (
	TransformLoc   Transform = iota // Hóa Lộc
	TransformQuyen                  // Hóa Quyền
	TransformKhoa                   // Hóa Khoa
	TransformKy                     // Hóa Kỵ
)

// TransformCount is the number of transformations.
const TransformCount = 4

// LifeStage is one of the 12 vòng Tràng Sinh stages, in cycle order.
type LifeStage uint8

const (
	LifeBirth    LifeStage = iota // Trường Sinh
	LifeBath                      // Mộc Dục
	LifeCap                       // Quan Đới
	LifeOffice                    // Lâm Quan
	LifePeak                      // Đế Vượng
	LifeDecline                   // Suy
	LifeSick                      // Bệnh
	LifeDeath                     // Tử
	LifeTomb                      // Mộ
	LifeExtinct                   // Tuyệt
	LifeConceive                  // Thai
	LifeNurture                   // Dưỡng
)

// SourceLayer says which natal or temporal layer produced an overlay.
type SourceLayer uint8

const (
	LayerNatal      SourceLayer = iota // bản mệnh
	LayerMajorCycle                    // đại vận (Đ.)
	LayerAnnual                        // lưu niên (L.)
	LayerMonthly                       // lưu nguyệt (monthly)
	LayerDaily                         // lưu nhật (daily)
	LayerHourly                        // lưu thời (hourly)
	LayerMinorCycle                    // tiểu hạn (TH)
)

// MarkerKind is the kind of boundary marker (Tuần/Triệt).
type MarkerKind uint8

const (
	MarkerTuan  MarkerKind = iota // Tuần
	MarkerTriet                   // Triệt
)

// RelationKind labels a graph edge.
type RelationKind uint8

const (
	EdgeContains RelationKind = iota
	EdgeHasRole
	EdgeBodySeat
	EdgeOpposes
	EdgeTriad
	EdgeFlanks
	EdgeHarmonizes
	EdgeTransforms
	EdgeActivatedByCycle
	EdgeAffectedByMarker
	EdgeFormsPattern
	EdgeSupportsPattern
)

// StarID is the registry key for a star (StarDef lives in package registry).
type StarID uint16

// ModifierKind labels the cause of a strength modifier on a placement.
// Modifiers are separate from base brightness — they record interpretation-layer
// effects (voids, afflictions) without folding them into the brightness value.
type ModifierKind uint8

const (
	ModifierNone  ModifierKind = iota
	ModifierTuan               // Tuần void: placement seat falls inside a Tuần span
	ModifierTriet              // Triệt void: placement seat falls inside a Triệt span
	ModifierHoaKy              // natal Hóa Kỵ affliction on this star
)
