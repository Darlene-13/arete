package models

type FieldType string

const (
	FieldText   FieldType = "text"
	FieldLong   FieldType = "long"
	FieldURL    FieldType = "url"
	FieldLinks  FieldType = "links"
	FieldMoney  FieldType = "money"
	FieldNumber FieldType = "number"
	FieldDay    FieldType = "day"
	FieldSelect FieldType = "select"
	FieldScore  FieldType = "score"
	FieldRating FieldType = "rating"
	FieldRef    FieldType = "ref"
	FieldRefs   FieldType = "refs"
)

type Field struct {
	Key, Label string
	Type       FieldType
	Hint       string
	Options    []string
	Target     string
	ByName     bool
}

type FieldGroup struct {
	Name   string
	Fields []Field
}

type Section struct {
	Kind, Slug, Name, One, Intro, Empty string
	Groups                              []FieldGroup
	Filters, Sorts                      []string
	ByCountry, Unique, Compare          bool
}

var (
	CountryRoles     = []string{"considering", "primary", "secondary", "current_home", "set_aside"}
	PathwayTypes     = []string{"second_bachelors", "masters_cs", "conversion_masters", "bridge", "specialised_masters", "research_masters", "phd", "other_route"}
	PathwayStatuses  = []string{"exploring", "leading_option", "backup", "ruled_out"}
	DegreeTypes      = []string{"bachelors", "masters", "conversion_masters", "bridge", "research_masters", "phd"}
	Eligibilities    = []string{"needs_investigation", "eligible", "potentially_eligible", "ineligible", "eligibility_unclear"}
	FundingTypes     = []string{"fully_funded", "full_tuition", "partial_tuition", "tuition_waiver", "research_assistantship", "teaching_assistantship", "fellowship", "external_sponsorship", "employer_sponsorship", "self_funded"}
	FundingCertainty = []string{"unverified", "confirmed", "competitive", "after_admission", "separate_application"}
	FundingStatuses  = []string{"discovered", "under_investigation", "assessing_eligibility", "eligible", "preparing", "submitted", "interview", "awarded", "rejected", "not_pursuing"}
	yesNo            = []string{"yes", "no", "sometimes"}
)

type Criterion struct{ Key, Label string }

type CriterionGroup struct {
	Name     string
	Criteria []Criterion
}

var PathwayCriteria = []CriterionGroup{
	{"Getting in", []Criterion{{"eligibility", "Academic eligibility"}, {"gpa", "GPA requirements"}, {"discipline", "Undergraduate discipline"}, {"prerequisites", "Prerequisite coursework"}}},
	{"Paying for it", []Criterion{{"tuition", "Tuition"}, {"living", "Living expenses"}, {"scholarships", "Scholarships"}, {"full_funding", "Full funding"}, {"assistantships", "Assistantships"}, {"risk", "Overall financial risk"}}},
	{"What it leads to", []Criterion{{"duration", "Programme duration"}, {"research", "Research opportunities"}, {"employment", "Employment prospects"}, {"immigration", "Immigration implications"}, {"career", "Career relevance"}}},
}

func criteriaGroups() (out []FieldGroup) {
	for _, g := range PathwayCriteria {
		group := FieldGroup{Name: g.Name}
		for _, c := range g.Criteria {
			group.Fields = append(group.Fields,
				Field{Key: c.Key + "_rating", Label: c.Label, Type: FieldRating, Hint: "1 works against you, 5 works for you."},
				Field{Key: c.Key + "_note", Label: "What you found", Type: FieldLong})
		}
		out = append(out, group)
	}
	return out
}

var (
	checking = FieldGroup{"Sources and checking", []Field{
		{Key: "sources", Label: "Source links", Type: FieldLinks, Hint: "One link per line. Prefer official pages."},
		{Key: "verified", Label: "Last verified", Type: FieldDay, Hint: "The day you last checked this against its source."},
	}}
	nextStep = FieldGroup{"Next step", []Field{
		{Key: "next_action", Label: "Next action", Type: FieldText},
		{Key: "next_action_day", Label: "Do it by", Type: FieldDay},
		{Key: "notes", Label: "Personal notes", Type: FieldLong},
	}}
	eligibility = FieldGroup{"Your eligibility", []Field{
		{Key: "eligibility", Label: "Eligibility", Type: FieldSelect, Options: Eligibilities},
		{Key: "eligibility_reason", Label: "Reason", Type: FieldLong, Hint: "What in the requirements led you to this?"},
	}}
)

var Profile = Section{Kind: KindProfile, Slug: "profile", Name: "My profile", One: "profile", Groups: []FieldGroup{
	{"Where you are", []Field{
		{Key: "home_country", Label: "Current country", Type: FieldText},
		{Key: "city", Label: "Current city", Type: FieldText},
		{Key: "nationality", Label: "Nationality", Type: FieldText},
	}},
	{"Education", []Field{
		{Key: "institution", Label: "Institution", Type: FieldText},
		{Key: "degree", Label: "Degree", Type: FieldText},
		{Key: "graduated", Label: "Graduation", Type: FieldText},
		{Key: "classification", Label: "Classification", Type: FieldText},
		{Key: "gpa", Label: "Actual GPA", Type: FieldText, Hint: "Leave this empty until you have the real figure. Include the scale, such as 3.1 out of 4."},
		{Key: "training", Label: "Additional training", Type: FieldLong},
	}},
	{"Work", []Field{
		{Key: "role", Label: "Current role", Type: FieldText},
		{Key: "experience", Label: "Experience", Type: FieldLong, Hint: "Dates and hours matter: some scholarships count hours worked after graduating."},
	}},
	{"Direction", []Field{
		{Key: "interests", Label: "Technical and academic interests", Type: FieldLong},
		{Key: "goal", Label: "Overarching goal", Type: FieldLong},
		{Key: "open_to", Label: "Routes you would accept", Type: FieldLong},
		{Key: "finances", Label: "Financial position", Type: FieldLong},
	}},
}}

var Sections = []Section{
	{Kind: KindCountry, Slug: "countries", Name: "Countries", One: "country", Unique: true, Compare: true, Filters: []string{"role"}, Sorts: []string{"name"},
		Intro: "Every place you’re considering. Add another whenever one becomes interesting.",
		Empty: "Add the first country you’re considering.",
		Groups: []FieldGroup{
			{"Overview", []Field{
				{Key: "role", Label: "Priority", Type: FieldSelect, Options: CountryRoles},
				{Key: "why", Label: "Why this country", Type: FieldLong},
			}},
			{"Money", []Field{
				{Key: "currency", Label: "Currency code", Type: FieldText, Hint: "Three letters, such as USD or GBP. Programme costs here use it."},
				{Key: "usd_rate", Label: "US dollars per 1 unit", Type: FieldNumber, Hint: "Lets you compare costs between countries. Use 1 for USD."},
				{Key: "living_note", Label: "Cost of living", Type: FieldLong},
			}},
			{"Study, work and staying", []Field{
				{Key: "student_visa", Label: "Student visa", Type: FieldLong},
				{Key: "post_study", Label: "Work after graduating", Type: FieldLong},
				{Key: "work_visa", Label: "Work visa routes", Type: FieldLong},
				{Key: "settlement", Label: "Long-term residence", Type: FieldLong},
			}},
			nextStep, checking,
		}},
	{Kind: KindPathway, Slug: "pathways", Name: "Pathways", One: "pathway", Compare: true, Filters: []string{"type", "status"}, Sorts: []string{"realism", "name"},
		Intro: "The academic routes open to you, judged on how realistic they are rather than how prestigious.",
		Empty: "Add a route you’re considering, such as a conversion master’s.",
		Groups: append(append([]FieldGroup{{"Overview", []Field{
			{Key: "type", Label: "Kind of route", Type: FieldSelect, Options: PathwayTypes},
			{Key: "status", Label: "Where it stands", Type: FieldSelect, Options: PathwayStatuses},
			{Key: "summary", Label: "Summary", Type: FieldLong},
			{Key: "questions", Label: "Questions to answer", Type: FieldLong},
			{Key: "findings", Label: "Findings so far", Type: FieldLong},
		}}}, criteriaGroups()...), nextStep, checking)},
	{Kind: KindUniversity, Slug: "universities", Name: "Universities", One: "university", ByCountry: true, Unique: true, Filters: []string{"institution_type"}, Sorts: []string{"name"},
		Intro: "Institutions, with their programmes and funding attached.",
		Empty: "Add a university you want to look into.",
		Groups: []FieldGroup{
			{"Institution", []Field{
				{Key: "country", Label: "Country", Type: FieldRef, Target: KindCountry, ByName: true, Hint: "Pick one, or type a new country to add it."},
				{Key: "city", Label: "City", Type: FieldText},
				{Key: "institution_type", Label: "Institution type", Type: FieldSelect, Options: []string{"public", "private", "other_type"}},
				{Key: "website", Label: "Official website", Type: FieldURL},
				{Key: "international_url", Label: "International admissions website", Type: FieldURL},
				{Key: "graduate_url", Label: "Graduate admissions website", Type: FieldURL},
				{Key: "department", Label: "Computer Science department", Type: FieldText},
				{Key: "department_url", Label: "Department website", Type: FieldURL},
				{Key: "research_centres", Label: "Relevant faculty and research centres", Type: FieldLong},
			}},
			nextStep, checking,
		}},
	{Kind: KindProgramme, Slug: "programmes", Name: "Programmes", One: "programme", ByCountry: true, Compare: true, Filters: []string{"degree_type", "eligibility"}, Sorts: []string{"score", "deadline", "cost", "name"},
		Intro: "Degrees you could apply to. Admission only counts as a win when there’s a realistic way to pay for it.",
		Empty: "Add a programme you want to assess.",
		Groups: []FieldGroup{
			{"Programme", []Field{
				{Key: "university", Label: "University", Type: FieldRef, Target: KindUniversity, ByName: true, Hint: "Pick one, or type a new university to add it."},
				{Key: "degree_type", Label: "Degree type", Type: FieldSelect, Options: DegreeTypes},
				{Key: "pathways", Label: "Part of these pathways", Type: FieldRefs, Target: KindPathway},
				{Key: "department", Label: "Department", Type: FieldText},
				{Key: "website", Label: "Programme website", Type: FieldURL},
				{Key: "months", Label: "Duration in months", Type: FieldNumber},
				{Key: "intakes", Label: "Available intakes", Type: FieldText},
				{Key: "deadline", Label: "Next application deadline", Type: FieldDay},
				{Key: "deadline_note", Label: "Other deadlines", Type: FieldLong},
				{Key: "curriculum", Label: "Curriculum and engineering depth", Type: FieldLong, Hint: "What it really teaches, whatever its name says."},
			}},
			{"Costs", []Field{
				{Key: "application_fee", Label: "Application fee", Type: FieldMoney, Hint: "In the country’s currency."},
				{Key: "tuition", Label: "Tuition per year", Type: FieldMoney},
				{Key: "living", Label: "Living expenses per year", Type: FieldMoney},
				{Key: "other_costs", Label: "Other costs per year", Type: FieldMoney, Hint: "Insurance, fees, books."},
			}},
			{"Admission requirements", []Field{
				{Key: "international", Label: "Accepts international students", Type: FieldSelect, Options: yesNo},
				{Key: "discipline", Label: "Undergraduate discipline", Type: FieldLong},
				{Key: "min_gpa", Label: "Minimum GPA or class", Type: FieldText},
				{Key: "competitive_gpa", Label: "Competitive GPA, if published", Type: FieldText},
				{Key: "maths", Label: "Mathematics prerequisites", Type: FieldLong},
				{Key: "programming", Label: "Programming prerequisites", Type: FieldLong},
				{Key: "coursework", Label: "Required coursework", Type: FieldLong},
				{Key: "credit_transfer", Label: "Transfer credit or advanced standing", Type: FieldLong},
				{Key: "gre", Label: "GRE", Type: FieldText},
				{Key: "english", Label: "English language", Type: FieldText},
				{Key: "work_experience", Label: "How work experience counts", Type: FieldLong},
			}},
			{"Study and outcomes", []Field{
				{Key: "thesis", Label: "Research or thesis", Type: FieldText},
				{Key: "internships", Label: "Internships", Type: FieldText},
				{Key: "assistantships", Label: "Assistantships", Type: FieldLong, Hint: "Being allowed to apply is not the same as being given one."},
				{Key: "stem", Label: "STEM designation or CIP code", Type: FieldText},
				{Key: "outcomes", Label: "Graduate outcomes", Type: FieldLong},
				{Key: "competitiveness", Label: "How competitive it is", Type: FieldLong},
			}},
			eligibility,
			{"Scores", []Field{
				{Key: "academic_score", Label: "Academic fit", Type: FieldScore},
				{Key: "career_score", Label: "Career relevance", Type: FieldScore},
				{Key: "funding_score", Label: "Funding potential", Type: FieldScore},
				{Key: "financial_score", Label: "Financial feasibility", Type: FieldScore},
			}},
			nextStep, checking,
		}},
	{Kind: KindFunding, Slug: "funding", Name: "Funding", One: "funding opportunity", ByCountry: true, Compare: true, Filters: []string{"status", "type", "certainty", "eligibility"}, Sorts: []string{"deadline", "name"},
		Intro: "Scholarships, assistantships and sponsorship, from discovery to award.",
		Empty: "Add a scholarship or another source of funding to investigate.",
		Groups: []FieldGroup{
			{"Opportunity", []Field{
				{Key: "provider", Label: "Provider", Type: FieldText},
				{Key: "type", Label: "Classification", Type: FieldSelect, Options: FundingTypes},
				{Key: "status", Label: "Pipeline stage", Type: FieldSelect, Options: FundingStatuses},
				{Key: "certainty", Label: "How certain is the money", Type: FieldSelect, Options: FundingCertainty, Hint: "Anything other than unverified needs a source and a date."},
				{Key: "website", Label: "Official website", Type: FieldURL},
				{Key: "opens", Label: "Applications open", Type: FieldDay},
				{Key: "deadline", Label: "Application deadline", Type: FieldDay},
				{Key: "deadline_note", Label: "Notes on the cycle", Type: FieldLong},
			}},
			{"What it applies to", []Field{
				{Key: "countries", Label: "Countries of study", Type: FieldRefs, Target: KindCountry},
				{Key: "universities", Label: "Universities", Type: FieldRefs, Target: KindUniversity},
				{Key: "programmes", Label: "Programmes", Type: FieldRefs, Target: KindProgramme},
				{Key: "programme_rules", Label: "Eligible programmes", Type: FieldLong},
				{Key: "levels", Label: "Degree levels covered", Type: FieldText},
			}},
			{"Who can apply", []Field{
				{Key: "nationalities", Label: "Nationality and residency", Type: FieldLong},
				{Key: "academic", Label: "Academic requirements", Type: FieldLong},
				{Key: "min_gpa", Label: "GPA requirement", Type: FieldText},
				{Key: "work_experience", Label: "Work experience", Type: FieldLong},
				{Key: "research", Label: "Research requirements", Type: FieldLong},
				{Key: "age", Label: "Age restrictions", Type: FieldText},
			}},
			{"What it covers", []Field{
				{Key: "tuition_cover", Label: "Tuition", Type: FieldText},
				{Key: "stipend", Label: "Living stipend", Type: FieldText},
				{Key: "accommodation", Label: "Accommodation", Type: FieldText},
				{Key: "travel", Label: "Travel allowance", Type: FieldText},
				{Key: "insurance", Label: "Health insurance", Type: FieldText},
				{Key: "research_allowance", Label: "Research allowance", Type: FieldText},
				{Key: "duration", Label: "Duration of funding", Type: FieldText},
				{Key: "renewal", Label: "Renewal requirements", Type: FieldLong},
				{Key: "return_home", Label: "Return-home obligations", Type: FieldLong},
			}},
			{"Applying", []Field{
				{Key: "documents", Label: "Required documents", Type: FieldLong},
				{Key: "procedure", Label: "Application procedure", Type: FieldLong},
				{Key: "stages", Label: "Selection stages", Type: FieldLong},
				{Key: "interview", Label: "Interview", Type: FieldLong},
				{Key: "contact", Label: "Contact details", Type: FieldLong},
			}},
			eligibility, nextStep, checking,
		}},
}

func SectionBySlug(slug string) (Section, bool) {
	return findSection(func(s Section) bool { return s.Slug == slug })
}

func SectionByKind(kind string) (Section, bool) {
	return findSection(func(s Section) bool { return s.Kind == kind })
}

func findSection(match func(Section) bool) (Section, bool) {
	if match(Profile) {
		return Profile, true
	}
	for _, s := range Sections {
		if match(s) {
			return s, true
		}
	}
	return Section{}, false
}

func (f Field) HasDefault() bool {
	return f.Key == "role" && f.Type == FieldSelect || f.Key == "status" || f.Key == "certainty" || f.Key == "eligibility"
}

func (s Section) Fields() (out []Field) {
	for _, g := range s.Groups {
		out = append(out, g.Fields...)
	}
	return out
}

func (s Section) Field(key string) (Field, bool) {
	for _, f := range s.Fields() {
		if f.Key == key {
			return f, true
		}
	}
	return Field{}, false
}
