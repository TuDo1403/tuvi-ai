package chart

// String returns the Vietnamese name of the palace
func (p *Palace) String() string {
	return p.GetName()
}

// Name returns the palace name
func (p *Palace) GetName() string {
	return p.Name
}

// DecadePeriod returns the decade period
func (p *Palace) GetDecadePeriod() int {
	return p.DecadePeriod
}

// YearlyPeriod returns the yearly period
func (p *Palace) GetYearlyPeriod() EarthlyBranch {
	return p.YearlyPeriod
}

// NumMainStars returns the number of main stars
func (p *Palace) GetNumMainStars() int {
	count := len(p.MainStars)
	if count == 0 {
		count = 1
	}
	return count
}

// Withdrawal returns the withdrawal status
func (p *Palace) GetWithdrawal() int {
	return p.Withdrawal
}

// Patrol returns the patrol status
func (p *Palace) GetPatrol() int {
	return p.Patrol
}

// PalaceBranch returns the palace branch
func (p *Palace) GetPalaceBranch() int {
	return p.PalaceBranch
}

// Additional getter methods needed by tests
func (p *Palace) GetBody() int {
	return p.Body
}

func (p *Palace) GetFlowingDecade() int {
	return p.FlowingDecade
}

func (p *Palace) GetFlowingDestroy() int {
	return p.FlowingDestroy
}

func (p *Palace) GetNumGoodStars() int {
	return p.NumGoodStars
}

func (p *Palace) GetNumBadStars() int {
	return p.NumBadStars
}

// SetWithdrawal sets the withdrawal status
func (p *Palace) SetWithdrawal(value int) {
	p.Withdrawal = value
}

// SetPatrol sets the patrol status
func (p *Palace) SetPatrol(value int) {
	p.Patrol = value
}

// IsBodyPalace checks if this palace is marked as body palace
func (p *Palace) IsBodyPalace() bool {
	return p.Body == 1
}

func NewPalace(name string, mainStars []Star, goodStars []Star, badStars []Star) *Palace {
	return &Palace{
		Name:      name,
		MainStars: mainStars,
		GoodStars: goodStars,
		BadStars:  badStars,
	}
}

// NewPalaceWithDetails creates a Palace with all possible fields for testing
func NewPalaceWithDetails(name string, mainStars, goodStars, badStars []Star, decadePeriod int, yearlyPeriod EarthlyBranch, numMainStars, withdrawal, patrol, palaceBranch, body int, lifeCycle string) *Palace {
	return &Palace{
		Name:         name,
		MainStars:    mainStars,
		GoodStars:    goodStars,
		BadStars:     badStars,
		DecadePeriod: decadePeriod,
		YearlyPeriod: yearlyPeriod,
		NumMainStars: numMainStars,
		Withdrawal:   withdrawal,
		Patrol:       patrol,
		PalaceBranch: palaceBranch,
		Body:         body,
		LifeCycle:    lifeCycle,
	}
}

// NewEmptyPalace creates an empty Palace with just a name
func NewEmptyPalace(name string) *Palace {
	return NewPalace(name, []Star{}, []Star{}, []Star{})
}

// GetAllStars returns all stars in this palace (main stars + good stars + bad stars)
func (p *Palace) GetAllStars() []Star {
	var allStars []Star
	allStars = append(allStars, p.GetMainStars()...)
	allStars = append(allStars, p.GetGoodStars()...)
	allStars = append(allStars, p.GetBadStars()...)

	// Only add lifecycle stars if lifecycle is explicitly set and meaningful
	if p.LifeCycle != "" && p.LifeCycle != "Unknown" {
		lifecycleStar := p.GetLifeCycleStar()
		if lifecycleStar.Name != "" {
			allStars = append(allStars, lifecycleStar)
		}
	}

	if p.GetPatrol() == 1 {
		allStars = append(allStars, Tuan)
	}

	if p.GetWithdrawal() == 1 {
		allStars = append(allStars, Triet)
	}

	return allStars
}

func (p *Palace) GetLifeCycleStar() Star {
	star, found := GetStarByName(p.LifeCycle)
	if !found {
		// Return empty star if not found
		return Star{Name: p.LifeCycle}
	}
	return *star
}

// GetFixedStars returns only fixed stars in this palace
func (p *Palace) GetFixedStars() []Star {
	var fixedStars []Star
	for _, star := range p.GetAllStars() {
		if star.IsFixedStar() {
			fixedStars = append(fixedStars, star)
		}
	}
	return fixedStars
}

// GetFlyingStars returns only flying stars in this palace
func (p *Palace) GetFlyingStars() []Star {
	var flyingStars []Star
	for _, star := range p.GetAllStars() {
		if star.IsFlyingStar() {
			flyingStars = append(flyingStars, star)
		}
	}
	return flyingStars
}

// GetMainStars returns the main stars in this palace
func (p *Palace) GetMainStars() []Star {
	var mainStars []Star
	mainStars = p.MainStars

	// Add Vcd (Vô chính diệu) if this palace has no main stars
	// This is standard TuVi behavior - empty palaces get VCD
	if len(mainStars) == 0 {
		mainStars = []Star{Vcd}
	}

	return mainStars
}

// GetGoodStars returns the beneficial stars in this palace
func (p *Palace) GetGoodStars() []Star {
	var goodStars []Star
	for _, star := range p.GoodStars {
		if !star.IsFlyingStar() {
			goodStars = append(goodStars, star)
		}
	}
	return goodStars
}

// GetBadStars returns the malefic stars in this palace
func (p *Palace) GetBadStars() []Star {
	var badStars []Star
	for _, star := range p.BadStars {
		if !star.IsFlyingStar() {
			badStars = append(badStars, star)
		}
	}
	return badStars
}

// HasStar checks if this palace contains a star with the given name
func (p *Palace) HasStar(starName string) bool {
	for _, star := range p.GetAllStars() {
		if star.Name == starName {
			return true
		}
	}
	return false
}

// GetStarByName returns the first star with the given name, or nil if not found
func (p *Palace) GetStarByName(starName string) *Star {
	for _, star := range p.GetAllStars() {
		if star.Name == starName {
			return &star
		}
	}
	return nil
}

// GetStarCount returns the total number of stars in this palace
func (p *Palace) GetStarCount() int {
	return len(p.GetAllStars())
}

// HasMainStar checks if this palace has any main stars
func (p *Palace) HasMainStar() bool {
	return len(p.GetMainStars()) > 0
}

// IsEmpty checks if this palace has no stars
func (p *Palace) IsEmpty() bool {
	return p.GetStarCount() == 0
}

// GetSubStars returns sub-stars (excluding flying stars) in this palace
func (p *Palace) GetSubStars() []Star {
	var subStars []Star
	// Include good stars and bad stars as sub stars, excluding flying stars
	allSubStars := append(p.GoodStars, p.BadStars...)
	for _, star := range allSubStars {
		if !star.IsFlyingStar() {
			subStars = append(subStars, star)
		}
	}
	return subStars
}

// PalaceType behavior methods

// String returns the Vietnamese name of the palace type
func (pt PalaceType) String() string {
	names := map[PalaceType]string{
		DestinyPalace:  "Mệnh",
		WealthPalace:   "Tài bạch",
		ChildrenPalace: "Tử tức",
		TravelPalace:   "Thiên di",
		ParentsPalace:  "Phụ mẫu",
		SpousePalace:   "Phu thê",
		HealthPalace:   "Tật ách",
		CareerPalace:   "Quan lộc",
		PropertyPalace: "Điền trạch",
		ServantsPalace: "Nô bộc",
		BrothersPalace: "Huynh đệ",
		BlessingPalace: "Phúc đức",
	}

	if name, ok := names[pt]; ok {
		return name
	}
	return ""
}

func (p *Palace) IsType(pt PalaceType) bool {
	return p.GetName() == pt.String()
}

func (p *Palace) GetTrineGroup() string {
	if p.IsInSelfWealthCareerTrine() {
		return "Mệnh - Tài - Quan"
	}
	if p.IsInParentChildServantTrine() {
		return "Phụ - Tử - Nô"
	}
	if p.IsInBlessingTravelTrine() {
		return "Phúc - Di - Phối"
	}
	if p.IsInPropertyBrotherHealthTrine() {
		return "Điền - Tật - Huynh"
	}
	return ""
}

// IsInSelfWealthCareerTrine checks if this palace is in a trine with self, wealth, and career
func (p *Palace) IsInSelfWealthCareerTrine() bool {
	return p.IsType(DestinyPalace) || p.IsType(WealthPalace) || p.IsType(CareerPalace)
}

// IsInParentChildServantTrine checks if this palace is in a trine with parent, child, and servant
func (p *Palace) IsInParentChildServantTrine() bool {
	return p.IsType(ChildrenPalace) || p.IsType(ParentsPalace) || p.IsType(ServantsPalace)
}

// IsInBlessingTravelTrine checks if this palace is in a trine with blessing, travel, and spouse
func (p *Palace) IsInBlessingTravelTrine() bool {
	return p.IsType(BlessingPalace) || p.IsType(TravelPalace) || p.IsType(SpousePalace)
}

// IsInPropertyBrotherHealthTrine checks if this palace is in a trine with property, brother, and health
func (p *Palace) IsInPropertyBrotherHealthTrine() bool {
	return p.IsType(PropertyPalace) || p.IsType(BrothersPalace) || p.IsType(HealthPalace)
}

// Additional getter methods for all private fields
func (p *Palace) GetLifeCycle() string {
	return p.LifeCycle
}

func (p *Palace) GetLifeCycleElem() int {
	return p.LifeCycleElem
}

func (p *Palace) GetMonthlyPeriod() int {
	return p.MonthlyPeriod
}

func (p *Palace) GetFlowingDecadeP() int {
	return p.FlowingDecadeP
}

func (p *Palace) GetFlowingDecadeN() string {
	return p.FlowingDecadeN
}

func (p *Palace) GetFlowingYearlyN() string {
	return p.FlowingYearlyN
}

func (p *Palace) GetWealthIn() *string {
	return p.WealthIn
}

func (p *Palace) GetTabooIn() *string {
	return p.TabooIn
}

func (p *Palace) GetPowerIn() *string {
	return p.PowerIn
}

func (p *Palace) GetFameIn() *string {
	return p.FameIn
}

func (p *Palace) GetPalaceStem() int {
	return p.PalaceStem
}

func (p *Palace) GetPalaceElement() int {
	return p.PalaceElement
}
