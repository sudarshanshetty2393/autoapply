package place

// subdivisionGroup is the states and provinces of one country. Each is written "CODE=Name|Other name": its postal code
// (left out when it has none worth reading, and the names may be empty when only the code is read).
type subdivisionGroup struct {
	country      string
	subdivisions []string
}

// subdivisionTable lists the states and provinces job strings name. A name implies its country; a capitalised code
// implies it too when its surroundings pick that reading (see entry.settleCode).
var subdivisionTable = []subdivisionGroup{
	// United States
	{"US", []string{
		"AL=Alabama", "AK=Alaska", "AZ=Arizona", "AR=Arkansas", "CA=California", "CO=Colorado", "CT=Connecticut",
		"DE=Delaware", "DC=District of Columbia", "FL=Florida", "GA=Georgia", "HI=Hawaii", "ID=Idaho", "IL=Illinois",
		"IN=Indiana", "IA=Iowa", "KS=Kansas", "KY=Kentucky", "LA=Louisiana", "ME=Maine", "MD=Maryland", "MA=Massachusetts",
		"MI=Michigan", "MN=Minnesota", "MS=Mississippi", "MO=Missouri", "MT=Montana", "NE=Nebraska", "NV=Nevada",
		"NH=New Hampshire", "NJ=New Jersey", "NM=New Mexico", "NY=New York State", "NC=North Carolina", "ND=North Dakota",
		"OH=Ohio", "OK=Oklahoma", "OR=Oregon", "PA=Pennsylvania", "RI=Rhode Island", "SC=South Carolina",
		"SD=South Dakota", "TN=Tennessee", "TX=Texas", "UT=Utah", "VT=Vermont", "VA=Virginia",
		"WA=Washington|Washington State", "WV=West Virginia", "WI=Wisconsin", "WY=Wyoming",
		"East Coast|West Coast|Pacific Northwest|Midwest|Tri-State Area|New England",
	}},
	// Canada
	{"CA", []string{
		"ON=Ontario", "QC=Quebec|Québec", "BC=British Columbia", "AB=Alberta", "MB=Manitoba", "SK=Saskatchewan",
		"NS=Nova Scotia", "NB=New Brunswick", "NL=Newfoundland and Labrador|Newfoundland", "PE=Prince Edward Island",
		"NT=Northwest Territories", "YT=Yukon", "NU=Nunavut",
	}},
	// Australia
	{"AU", []string{
		"NSW=New South Wales", "VIC=", "QLD=Queensland", "WA=Western Australia", "SA=South Australia", "TAS=Tasmania",
		"ACT=Australian Capital Territory", "NT=Northern Territory",
	}},
	// India
	{"IN", []string{
		"AP=Andhra Pradesh", "AR=Arunachal Pradesh", "AS=Assam", "BR=Bihar", "CT=Chhattisgarh|Chattisgarh", "CG=", "GA=",
		"GJ=Gujarat", "HR=Haryana", "HP=Himachal Pradesh", "JH=Jharkhand", "KA=Karnataka", "KL=Kerala",
		"MP=Madhya Pradesh", "MH=Maharashtra", "MN=Manipur", "ML=Meghalaya", "MZ=Mizoram", "NL=Nagaland",
		"OR=Odisha|Orissa", "OD=", "PB=Punjab", "RJ=Rajasthan", "SK=Sikkim", "TN=Tamil Nadu|Tamilnadu", "TG=Telangana",
		"TS=", "TR=Tripura", "UP=Uttar Pradesh", "UT=Uttarakhand|Uttaranchal", "UK=", "WB=West Bengal",
		"JK=Jammu and Kashmir|Jammu & Kashmir|Kashmir", "LA=Ladakh", "DL=NCT of Delhi|Delhi NCT", "PY=",
		"AN=Andaman and Nicobar Islands|Andaman and Nicobar", "DN=Dadra and Nagar Haveli", "LD=Lakshadweep",
		"Daman and Diu",
	}},
	// Regions of other countries that job boards spell out
	{"DE", []string{
		"Bavaria|Bayern|Baden-Württemberg|Baden-Wurttemberg|North Rhine-Westphalia|Nordrhein-Westfalen|Hesse|Hessen",
		"Lower Saxony|Niedersachsen|Saxony|Sachsen|Brandenburg|Schleswig-Holstein|Rhineland-Palatinate",
	}},
	{"NL", []string{
		"North Holland|Noord-Holland|South Holland|Zuid-Holland|North Brabant|Noord-Brabant",
	}},
	{"CZ", []string{
		"South Moravian|South Moravia|Bohemia|Moravia",
	}},
	{"ES", []string{
		"Catalonia|Cataluña|Catalunya|Andalusia|Basque Country",
	}},
	{"IT", []string{
		"Lombardy|Lombardia|Lazio|Piedmont",
	}},
	{"FR", []string{
		"Île-de-France|Ile-de-France|Auvergne-Rhône-Alpes",
	}},
	{"CH", []string{
		"Canton of Zurich",
	}},
	{"BR", []string{
		"São Paulo State",
	}},
	{"MX", []string{
		"Jalisco|Nuevo León|Nuevo Leon",
	}},
	{"CN", []string{
		"Guangdong|Jiangsu|Zhejiang",
	}},
	{"PH", []string{
		"Metro Manila|National Capital Region",
	}},
	{"AE", []string{
		"Emirate of Dubai",
	}},
}
