package discovery

import (
	"math"
	"strings"
	"time"
)

// Weights of the rule-based compatibility model (sum = 1.0). This is the MVP
// stand-in for the AI compatibility scorer in the PRD; the weights are kept in
// one place so they can be tuned or replaced by a learned model later.
var weights = struct {
	Skill, Interest, Role, Experience, Location, Availability, Context, Activity float64
}{
	Skill:        0.24,
	Interest:     0.20,
	Role:         0.16,
	Experience:   0.10,
	Location:     0.08,
	Availability: 0.08,
	Context:      0.08,
	Activity:     0.06,
}

var experienceRank = map[string]float64{"beginner": 0, "intermediate": 1, "advanced": 2, "expert": 3}

// scoreContext carries per-request signals (e.g. roles a project is hiring for).
type scoreContext struct {
	mode        Mode
	hackathonID uint64
	rolesNeeded map[uint64]struct{}
	now         time.Time
}

// score computes compatibility of cand for viewer me, returning 0..100.
func score(me, cand *candidate, sc scoreContext) (float64, ScoreBreakdown) {
	var b ScoreBreakdown

	// Skill fit: shared skills matter, but so does bringing something new.
	// 60% overlap (Jaccard) + 40% complementarity (fraction of cand's skills I lack).
	overlap := jaccard(me.Skills, cand.Skills)
	complement := 0.0
	if len(cand.Skills) > 0 {
		newSkills := 0
		for s := range cand.Skills {
			if _, ok := me.Skills[s]; !ok {
				newSkills++
			}
		}
		complement = float64(newSkills) / float64(len(cand.Skills))
	}
	b.SkillFit = 0.6*overlap + 0.4*complement

	// Interest overlap: shared domains -> shared motivation.
	b.InterestOverlap = jaccard(me.Interests, cand.Interests)

	// Role fit: complementary roles form balanced teams. If a project context
	// lists needed roles, a candidate covering one is a strong signal.
	b.RoleFit = roleFit(me.Roles, cand.Roles, sc.rolesNeeded)

	// Experience: closer levels collaborate more smoothly; 1 level apart is fine.
	diff := math.Abs(experienceRank[me.ExperienceLevel] - experienceRank[cand.ExperienceLevel])
	b.Experience = math.Max(0, 1-diff/3)

	// Location: same city > same country > remote-friendly > else.
	b.Location = locationScore(me, cand)

	// Availability.
	switch cand.Availability {
	case "available":
		b.Availability = 1
	case "busy":
		b.Availability = 0.5
	default:
		b.Availability = 0
	}

	// Shared context: same hackathon(s) now / in hackathon mode the chosen event.
	if sc.mode == ModeHackathon && sc.hackathonID > 0 {
		if _, ok := cand.Hackathons[sc.hackathonID]; ok {
			b.SharedContext = 1
		}
	} else {
		shared := 0
		for h := range me.Hackathons {
			if _, ok := cand.Hackathons[h]; ok {
				shared++
			}
		}
		if shared > 0 {
			b.SharedContext = math.Min(1, 0.5+0.25*float64(shared))
		}
	}

	// Activity: recently active users respond; brand-new users get a small boost
	// (cold-start mitigation from the PRD's business rules).
	b.Activity = activityScore(cand, sc.now)

	total := weights.Skill*b.SkillFit +
		weights.Interest*b.InterestOverlap +
		weights.Role*b.RoleFit +
		weights.Experience*b.Experience +
		weights.Location*b.Location +
		weights.Availability*b.Availability +
		weights.Context*b.SharedContext +
		weights.Activity*b.Activity

	return math.Round(total*10000) / 100, b // 2-decimal percentage
}

func jaccard(a, b map[uint64]struct{}) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if _, ok := b[k]; ok {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func roleFit(mine, theirs, needed map[uint64]struct{}) float64 {
	if len(needed) > 0 {
		for r := range theirs {
			if _, ok := needed[r]; ok {
				return 1
			}
		}
		return 0.2
	}
	if len(mine) == 0 || len(theirs) == 0 {
		return 0.5
	}
	shared := 0
	for r := range theirs {
		if _, ok := mine[r]; ok {
			shared++
		}
	}
	switch {
	case shared == 0:
		return 1.0 // fully complementary
	case shared < len(theirs):
		return 0.6 // partial overlap
	default:
		return 0.3 // identical role set
	}
}

func locationScore(me, cand *candidate) float64 {
	city := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	if me.LocationCity.Valid && cand.LocationCity.Valid && city(me.LocationCity.String) == city(cand.LocationCity.String) && me.LocationCity.String != "" {
		return 1
	}
	if me.LocationCountry.Valid && cand.LocationCountry.Valid && city(me.LocationCountry.String) == city(cand.LocationCountry.String) && me.LocationCountry.String != "" {
		return 0.6
	}
	if me.IsRemoteOK && cand.IsRemoteOK {
		return 0.5
	}
	return 0.1
}

func activityScore(c *candidate, now time.Time) float64 {
	s := 0.2
	if c.LastActiveAt.Valid {
		switch age := now.Sub(c.LastActiveAt.Time); {
		case age < 24*time.Hour:
			s = 1
		case age < 7*24*time.Hour:
			s = 0.7
		case age < 30*24*time.Hour:
			s = 0.4
		}
	}
	if now.Sub(c.CreatedAt) < 7*24*time.Hour {
		s = math.Min(1, s+0.2) // boost new users
	}
	return s
}
