package templates

import (
	"uuid"

	"github.com/Darlene-13/arete/internal/postgres/db"
)

const levelBuilds = 4

var areaNames = map[string]string{"backend": "Backend", "infrastructure": "Infrastructure", "agentic": "Agentic & AI Infra"}

var areaIntros = map[string]string{
	"backend":        "Services, APIs, databases and the systems behind them.",
	"infrastructure": "Cloud, networking, containers, deployment and keeping things running.",
	"agentic":        "Building agents, and the infrastructure that AI runs on.",
}

func AreaName(area string) string { return areaNames[area] }

func PathNav(area string) string {
	if area != "" {
		return "engineering"
	}
	return "learning"
}

func (d EngineeringData) topicsOf(path uuid.UUID) []db.ListAreaTopicsRow {
	var out []db.ListAreaTopicsRow
	for _, t := range d.Topics {
		if t.PathID == path {
			out = append(out, t)
		}
	}
	return out
}

func (d EngineeringData) minutes() int64 {
	var n int64
	for _, p := range d.Paths {
		n += p.Minutes
	}
	return n
}

func (d EngineeringData) built() string {
	n := 0
	for _, t := range d.Topics {
		if t.Level >= levelBuilds {
			n++
		}
	}
	return num(n)
}
