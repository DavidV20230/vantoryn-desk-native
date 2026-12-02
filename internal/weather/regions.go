package weather

import "strings"

// ISO country selectors are independent of the display language and the
// small offline list of frequently used cities.
const countryFilterCodes = " AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS YE YT ZA ZM ZW "

func weatherCountryFilter(value string) string {
	q := strings.TrimSpace(value)
	explicit := false
	if i := strings.IndexByte(q, ':'); i >= 0 && strings.EqualFold(strings.TrimSpace(q[:i]), "country") {
		explicit = true
		q = strings.TrimSpace(q[i+1:])
	}
	switch strings.ToLower(q) {
	case "uk":
		return "GB"
	case "canada", "加拿大", "カナダ":
		return "CA"
	}
	for code, names := range localizedCountries {
		for _, name := range names {
			if strings.EqualFold(name, q) {
				return code
			}
		}
	}
	upper := strings.ToUpper(q)
	// Preserve 'Los Angeles, CA' as California; country:CA is unambiguous.
	if len(upper) == 2 && explicit && strings.Contains(countryFilterCodes, " "+upper+" ") {
		return upper
	}
	return ""
}
