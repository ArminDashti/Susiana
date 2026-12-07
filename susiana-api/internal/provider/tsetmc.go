package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	ErrInstrumentNotFound = errors.New("instrument not found")
	ErrUpstream           = errors.New("tsetmc upstream unavailable")
)

const (
	tsetmcLoaderURL   = "https://old.tsetmc.com/Loader.aspx?ParTree=151311&i=%s"
	tsetmcInfoURL     = "https://cdn.tsetmc.com/api/Instrument/GetInstrumentInfo/%s"
	tsetmcDailyURL    = "https://cdn.tsetmc.com/api/ClosingPrice/GetClosingPriceDailyList/%s/0"
	tsetmcLimitsURL   = "https://cdn.tsetmc.com/api/BestLimits/%s"
	tsetmcScreenerURL = "https://cdn.tsetmc.com/api/ClosingPrice/GetMarketWatch?market=0&paperTypes%5B0%5D=1&showTraded=false&withBestLimits=false&h=12"
)

type TseOrderLevel struct {
	Price  float64 `json:"price"`
	Volume float64 `json:"volume"`
	Count  float64 `json:"count"`
}

type TseHistoryRow struct {
	Date     string  `json:"date"`
	Open     float64 `json:"open"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	Close    float64 `json:"close"`
	Last     float64 `json:"last"`
	Volume   float64 `json:"volume"`
	Turnover float64 `json:"turnover"`
	Trades   float64 `json:"trades"`
}

type TseInstrument struct {
	InsCode           string          `json:"ins_code"`
	Isin              string          `json:"isin"`
	NameFA            string          `json:"name_fa"`
	NameEN            string          `json:"name_en"`
	Ticker            string          `json:"ticker"`
	Sector            string          `json:"sector"`
	Board             string          `json:"board"`
	MarketSegment     string          `json:"market_segment"`
	TradingStatus     string          `json:"trading_status"`
	SharesOutstanding float64         `json:"shares_outstanding"`
	BaseVolume        float64         `json:"base_volume"`
	EPS               float64         `json:"eps"`
	PERatio           float64         `json:"pe_ratio"`
	PSRatio           float64         `json:"ps_ratio"`
	PriceMin          float64         `json:"price_min"`
	PriceMax          float64         `json:"price_max"`
	WeekLow           float64         `json:"week_low"`
	WeekHigh          float64         `json:"week_high"`
	YearLow           float64         `json:"year_low"`
	YearHigh          float64         `json:"year_high"`
	AvgMonthlyVolume  float64         `json:"avg_monthly_volume"`
	Last              float64         `json:"last"`
	Close             float64         `json:"close"`
	Open              float64         `json:"open"`
	PrevClose         float64         `json:"prev_close"`
	DayLow            float64         `json:"day_low"`
	DayHigh           float64         `json:"day_high"`
	Change            float64         `json:"change"`
	ChangePct         float64         `json:"change_pct"`
	Volume            float64         `json:"volume"`
	Turnover          float64         `json:"turnover"`
	Trades            float64         `json:"trades"`
	AsOf              string          `json:"as_of"`
	History           []TseHistoryRow `json:"history"`
	Bids              []TseOrderLevel `json:"bids"`
	Asks              []TseOrderLevel `json:"asks"`
}

// TseScreenerRow is one equity row from the market watch, shaped for a screener.
type TseScreenerRow struct {
	InsCode       string  `json:"ins_code"`
	Isin          string  `json:"isin"`
	Ticker        string  `json:"ticker"`
	Company       string  `json:"company"`
	Board         string  `json:"board"`
	MarketSegment string  `json:"market_segment"`
	SectorCode    string  `json:"sector_code"`
	PrevClose     float64 `json:"prev_close"`
	Last          float64 `json:"last"`
	Open          float64 `json:"open"`
	Low           float64 `json:"low"`
	High          float64 `json:"high"`
	Close         float64 `json:"close"`
	Volume        float64 `json:"volume"`
	Value         float64 `json:"value"`
	Trades        float64 `json:"trades"`
	Change        float64 `json:"change"`
	ChangePct     float64 `json:"change_pct"`
	EPS           float64 `json:"eps"`
	PE            float64 `json:"pe"`
}

type tsetmcCacheEntry struct {
	instrument *TseInstrument
	expires    time.Time
}

type tsetmcScreenerCache struct {
	rows    []TseScreenerRow
	updated time.Time
	expires time.Time
}

type TsetmcProvider struct {
	client *http.Client
	ttl    time.Duration
	mu     sync.Mutex
	cache  map[string]tsetmcCacheEntry

	screenerTTL   time.Duration
	screenerMu    sync.Mutex
	screenerCache *tsetmcScreenerCache
}

func NewTsetmcProvider() *TsetmcProvider {
	return &TsetmcProvider{
		client:      &http.Client{Timeout: 25 * time.Second},
		ttl:         60 * time.Second,
		cache:       make(map[string]tsetmcCacheEntry),
		screenerTTL: 30 * time.Second,
	}
}

func (p *TsetmcProvider) Instrument(insCode string) (*TseInstrument, error) {
	insCode = strings.TrimSpace(insCode)
	if insCode == "" {
		return nil, ErrInstrumentNotFound
	}
	p.mu.Lock()
	entry, cached := p.cache[insCode]
	p.mu.Unlock()
	if cached && time.Now().Before(entry.expires) {
		return entry.instrument, nil
	}

	instrument, err := p.fetch(insCode)
	if err != nil {
		if cached {
			return entry.instrument, nil
		}
		return nil, err
	}

	p.mu.Lock()
	p.cache[insCode] = tsetmcCacheEntry{instrument: instrument, expires: time.Now().Add(p.ttl)}
	p.mu.Unlock()
	return instrument, nil
}

// Screener returns the full TSE equity market watch with data shaped for a screener.
// The result is cached briefly; a stale cache is served when the upstream is unavailable.
func (p *TsetmcProvider) Screener() ([]TseScreenerRow, time.Time, error) {
	p.screenerMu.Lock()
	cached := p.screenerCache
	p.screenerMu.Unlock()
	if cached != nil && time.Now().Before(cached.expires) {
		return cached.rows, cached.updated, nil
	}

	body, err := p.get(tsetmcScreenerURL)
	if err != nil {
		if cached != nil {
			return cached.rows, cached.updated, nil
		}
		return nil, time.Time{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}

	var payload tsetmcMarketWatchResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		if cached != nil {
			return cached.rows, cached.updated, nil
		}
		return nil, time.Time{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}

	rows := make([]TseScreenerRow, 0, len(payload.MarketWatch))
	for _, item := range payload.MarketWatch {
		if strings.TrimSpace(item.Ticker) == "" || !equityInstrumentTypes[item.YVal] {
			continue
		}
		row := TseScreenerRow{
			InsCode:       item.InsCode,
			Isin:          item.InsID,
			Ticker:        strings.TrimSpace(item.Ticker),
			Company:       strings.TrimSpace(item.Company),
			Board:         item.Board,
			MarketSegment: screenerSegment(item.Board),
			SectorCode:    strings.TrimSpace(item.SectorCode),
			PrevClose:     item.PrevClose,
			Last:          item.Last,
			Open:          item.Open,
			Low:           item.Low,
			High:          item.High,
			Close:         item.Close,
			Volume:        item.Volume,
			Value:         item.Value,
			Trades:        item.Trades,
			Change:        item.Change,
			EPS:           item.EPS,
			PE:            float64(item.PE),
		}
		if row.Last > 0 {
			row.Change = row.Last - row.PrevClose
		}
		if row.PrevClose > 0 {
			row.ChangePct = row.Change / row.PrevClose * 100
		}
		rows = append(rows, row)
	}

	// Iranian screeners default to trade value, so the most liquid names lead.
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Value > rows[j].Value })

	updated := time.Now()
	p.screenerMu.Lock()
	p.screenerCache = &tsetmcScreenerCache{rows: rows, updated: updated, expires: updated.Add(p.screenerTTL)}
	p.screenerMu.Unlock()
	return rows, updated, nil
}

func (p *TsetmcProvider) fetch(insCode string) (*TseInstrument, error) {
	inst := &TseInstrument{InsCode: insCode, History: []TseHistoryRow{}, Bids: []TseOrderLevel{}, Asks: []TseOrderLevel{}}

	var info tsetmcInfoResponse
	infoBody, infoErr := p.get(fmt.Sprintf(tsetmcInfoURL, insCode))
	infoOK := false
	if infoErr == nil {
		if json.Unmarshal(infoBody, &info) == nil && info.InstrumentInfo.CIsin != "" {
			infoOK = true
			applyInfo(inst, &info)
		}
	}

	var loaderErr error
	if !infoOK {
		var loaderBody []byte
		loaderBody, loaderErr = p.get(fmt.Sprintf(tsetmcLoaderURL, insCode))
		if loaderErr == nil {
			applyLoader(inst, string(loaderBody))
		}
	}

	if inst.Isin == "" {
		if infoErr != nil && loaderErr != nil {
			return nil, fmt.Errorf("%w: %v", ErrUpstream, infoErr)
		}
		return nil, ErrInstrumentNotFound
	}
	if inst.Ticker == "" {
		inst.Ticker = inst.NameEN
	}

	var daily tsetmcDailyResponse
	var limits tsetmcLimitsResponse
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if body, err := p.get(fmt.Sprintf(tsetmcDailyURL, insCode)); err == nil {
			_ = json.Unmarshal(body, &daily)
		}
	}()
	go func() {
		defer wg.Done()
		if body, err := p.get(fmt.Sprintf(tsetmcLimitsURL, insCode)); err == nil {
			_ = json.Unmarshal(body, &limits)
		}
	}()
	wg.Wait()

	applyDaily(inst, &daily)
	applyLimits(inst, &limits)

	if inst.Last == 0 {
		inst.Last = inst.Close
	}
	if inst.Last == 0 {
		inst.Last = inst.PrevClose
	}
	if inst.Close == 0 {
		inst.Close = inst.Last
	}
	inst.Change = inst.Last - inst.PrevClose
	if inst.PrevClose != 0 {
		inst.ChangePct = inst.Change / inst.PrevClose * 100
	}
	if inst.EPS != 0 {
		inst.PERatio = inst.Last / inst.EPS
	}
	return inst, nil
}

func (p *TsetmcProvider) get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.Header.Set("Accept", "text/html,application/json;q=0.9,*/*;q=0.8")
	req.Header.Set("Referer", "https://old.tsetmc.com/")

	res, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tsetmc %s: http %d", url, res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, 8<<20))
}

type tsetmcInfoResponse struct {
	InstrumentInfo struct {
		Eps struct {
			EstimatedEPS string  `json:"estimatedEPS"`
			SectorPE     float64 `json:"sectorPE"`
			Psr          float64 `json:"psr"`
		} `json:"eps"`
		Sector struct {
			LSecVal string `json:"lSecVal"`
		} `json:"sector"`
		StaticThreshold struct {
			PsGelStaMax float64 `json:"psGelStaMax"`
			PsGelStaMin float64 `json:"psGelStaMin"`
		} `json:"staticThreshold"`
		MinWeek       float64 `json:"minWeek"`
		MaxWeek       float64 `json:"maxWeek"`
		MinYear       float64 `json:"minYear"`
		MaxYear       float64 `json:"maxYear"`
		QTotTran5JAvg float64 `json:"qTotTran5JAvg"`
		InsCode       string  `json:"insCode"`
		CIsin         string  `json:"cIsin"`
		LVal30        string  `json:"lVal30"`
		LVal18        string  `json:"lVal18"`
		LVal18AFC     string  `json:"lVal18AFC"`
		CgrValCot     string  `json:"cgrValCot"`
		ZTitad        float64 `json:"zTitad"`
		BaseVol       float64 `json:"baseVol"`
		FlowTitle     string  `json:"flowTitle"`
	} `json:"instrumentInfo"`
}

type tsetmcDailyResponse struct {
	ClosingPriceDaily []struct {
		DEven          int64   `json:"dEven"`
		PClosing       float64 `json:"pClosing"`
		PDrCotVal      float64 `json:"pDrCotVal"`
		PriceFirst     float64 `json:"priceFirst"`
		PriceMin       float64 `json:"priceMin"`
		PriceMax       float64 `json:"priceMax"`
		PriceYesterday float64 `json:"priceYesterday"`
		QTotTran5J     float64 `json:"qTotTran5J"`
		QTotCap        float64 `json:"qTotCap"`
		ZTotTran       float64 `json:"zTotTran"`
	} `json:"closingPriceDaily"`
}

type tsetmcLimitsResponse struct {
	BestLimits []struct {
		Number    int     `json:"number"`
		QTitMeDem float64 `json:"qTitMeDem"`
		ZOrdMeDem float64 `json:"zOrdMeDem"`
		PMeDem    float64 `json:"pMeDem"`
		PMeOf     float64 `json:"pMeOf"`
		ZOrdMeOf  float64 `json:"zOrdMeOf"`
		QTitMeOf  float64 `json:"qTitMeOf"`
	} `json:"bestLimits"`
}

type tsetmcMarketWatchResponse struct {
	MarketWatch []struct {
		Ticker     string    `json:"lva"`
		Company    string    `json:"lvc"`
		InsCode    string    `json:"insCode"`
		InsID      string    `json:"insID"`
		Board      string    `json:"cGrValCot"`
		SectorCode string    `json:"csv"`
		YVal       int       `json:"yVal"`
		PrevClose  float64   `json:"py"`
		Last       float64   `json:"pdv"`
		Open       float64   `json:"pf"`
		Low        float64   `json:"pmn"`
		High       float64   `json:"pmx"`
		Close      float64   `json:"pcl"`
		Volume     float64   `json:"qtj"`
		Value      float64   `json:"qtc"`
		Trades     float64   `json:"ztt"`
		Change     float64   `json:"pc"`
		EPS        float64   `json:"eps"`
		PE         flexFloat `json:"pe"`
	} `json:"marketwatch"`
}

// flexFloat accepts a number, a numeric string, or null from tsetmc payloads.
type flexFloat float64

func (f *flexFloat) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		*f = 0
		return nil
	}
	*f = flexFloat(v)
	return nil
}

func screenerSegment(board string) string {
	switch board {
	case "N1":
		return "Main Board"
	case "N2":
		return "Second Market"
	case "N3":
		return "Third Market"
	default:
		return "Base Market"
	}
}

var (
	loaderVarPattern = regexp.MustCompile(`(?m)\b([A-Za-z][A-Za-z0-9]*)\s*=\s*(?:'([^']*)'|(-?[0-9]+(?:\.[0-9]+)?))`)
	boardLabels      = map[string]string{
		"N1": "First Market (Main Board)",
		"N2": "Second Market",
		"N3": "Third Market",
	}
	// yVal groups from the TSETMC market watch: 300, 303, 309, and 313 are equity shares.
	// Other groups cover bonds, sukuk, funds, options, futures, and rights, which a stock screener excludes.
	equityInstrumentTypes = map[int]bool{300: true, 303: true, 309: true, 313: true}
)

func loaderVars(content string) map[string]string {
	vars := make(map[string]string)
	for _, m := range loaderVarPattern.FindAllStringSubmatch(content, -1) {
		if _, seen := vars[m[1]]; seen {
			continue
		}
		value := m[2]
		if value == "" {
			value = m[3]
		}
		vars[m[1]] = value
	}
	return vars
}

func applyLoader(inst *TseInstrument, content string) {
	vars := loaderVars(content)
	number := func(key string) float64 {
		v, _ := strconv.ParseFloat(strings.TrimSpace(vars[key]), 64)
		return v
	}
	if v := vars["CIsin"]; v != "" {
		inst.Isin = v
	}
	if v := vars["Title"]; v != "" {
		inst.NameFA = v
	}
	if v := vars["LVal18AFC"]; v != "" {
		inst.Ticker = v
	}
	if v := vars["CgrValCot"]; v != "" {
		inst.Board = v
		inst.MarketSegment = boardLabels[v]
	}
	if v := vars["CSecVal"]; v != "" {
		inst.Sector = strings.TrimSpace(v)
	}
	inst.BaseVolume = number("BaseVol")
	inst.SharesOutstanding = number("ZTitad")
	inst.EPS = number("EstimatedEPS")
	inst.PriceMin = number("PSGelStaMin")
	inst.PriceMax = number("PSGelStaMax")
	inst.WeekLow = number("MinWeek")
	inst.WeekHigh = number("MaxWeek")
	inst.YearLow = number("MinYear")
	inst.YearHigh = number("MaxYear")
	inst.AvgMonthlyVolume = number("QTotTran5JAvg")
}

func applyInfo(inst *TseInstrument, info *tsetmcInfoResponse) {
	i := info.InstrumentInfo
	if i.LVal18AFC != "" {
		inst.Ticker = i.LVal18AFC
	}
	if i.CIsin != "" {
		inst.Isin = i.CIsin
	}
	if i.LVal30 != "" {
		inst.NameFA = i.LVal30
	}
	if i.LVal18 != "" {
		inst.NameEN = i.LVal18
	}
	if i.CgrValCot != "" {
		inst.Board = i.CgrValCot
		inst.MarketSegment = boardLabels[i.CgrValCot]
	}
	if i.Sector.LSecVal != "" {
		inst.Sector = strings.TrimSpace(i.Sector.LSecVal)
	}
	if i.FlowTitle != "" {
		inst.TradingStatus = i.FlowTitle
	}
	if i.ZTitad != 0 {
		inst.SharesOutstanding = i.ZTitad
	}
	if i.BaseVol != 0 {
		inst.BaseVolume = i.BaseVol
	}
	if eps, err := strconv.ParseFloat(strings.TrimSpace(i.Eps.EstimatedEPS), 64); err == nil {
		inst.EPS = eps
	}
	if i.StaticThreshold.PsGelStaMin != 0 {
		inst.PriceMin = i.StaticThreshold.PsGelStaMin
	}
	if i.StaticThreshold.PsGelStaMax != 0 {
		inst.PriceMax = i.StaticThreshold.PsGelStaMax
	}
	if i.MinWeek != 0 {
		inst.WeekLow = i.MinWeek
	}
	if i.MaxWeek != 0 {
		inst.WeekHigh = i.MaxWeek
	}
	if i.MinYear != 0 {
		inst.YearLow = i.MinYear
	}
	if i.MaxYear != 0 {
		inst.YearHigh = i.MaxYear
	}
	if i.QTotTran5JAvg != 0 {
		inst.AvgMonthlyVolume = i.QTotTran5JAvg
	}
}

func applyDaily(inst *TseInstrument, daily *tsetmcDailyResponse) {
	rows := daily.ClosingPriceDaily
	if len(rows) == 0 {
		return
	}
	sessionIdx := 0
	for idx := range rows {
		if rows[idx].QTotTran5J > 0 {
			sessionIdx = idx
			break
		}
	}
	session := rows[sessionIdx]
	inst.PrevClose = session.PriceYesterday
	inst.Close = session.PClosing
	inst.Last = session.PDrCotVal
	inst.Open = session.PriceFirst
	inst.DayLow = session.PriceMin
	inst.DayHigh = session.PriceMax
	inst.Volume = session.QTotTran5J
	inst.Turnover = session.QTotCap
	inst.Trades = session.ZTotTran
	inst.AsOf = evenToISO(session.DEven)

	limit := 90
	history := make([]TseHistoryRow, 0, limit)
	for idx := 0; idx < len(rows) && idx < limit; idx++ {
		row := rows[idx]
		if row.QTotTran5J <= 0 {
			continue
		}
		history = append(history, TseHistoryRow{
			Date:     evenToISO(row.DEven),
			Open:     row.PriceFirst,
			High:     row.PriceMax,
			Low:      row.PriceMin,
			Close:    row.PClosing,
			Last:     row.PDrCotVal,
			Volume:   row.QTotTran5J,
			Turnover: row.QTotCap,
			Trades:   row.ZTotTran,
		})
	}
	for left, right := 0, len(history)-1; left < right; left, right = left+1, right-1 {
		history[left], history[right] = history[right], history[left]
	}
	inst.History = history
}

func applyLimits(inst *TseInstrument, limits *tsetmcLimitsResponse) {
	for _, lvl := range limits.BestLimits {
		if lvl.PMeDem > 0 {
			inst.Bids = append(inst.Bids, TseOrderLevel{Price: lvl.PMeDem, Volume: lvl.QTitMeDem, Count: lvl.ZOrdMeDem})
		}
		if lvl.PMeOf > 0 {
			inst.Asks = append(inst.Asks, TseOrderLevel{Price: lvl.PMeOf, Volume: lvl.QTitMeOf, Count: lvl.ZOrdMeOf})
		}
	}
}

func evenToISO(dEven int64) string {
	if dEven <= 0 {
		return ""
	}
	year := dEven / 10000
	month := dEven / 100 % 100
	day := dEven % 100
	return fmt.Sprintf("%04d-%02d-%02d", year, month, day)
}
