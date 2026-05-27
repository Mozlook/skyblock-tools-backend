package mayor

import (
	"strings"

	"skyblock-daily/backend/internal/hypixel"
)

func NormalizeElectionResponse(raw *hypixel.ElectionResponse) State {
	mayorPerks := normalizePerks(raw.Mayor.Perks)

	state := State{
		Mayor: Person{
			Key:   strings.TrimSpace(raw.Mayor.Key),
			Name:  strings.TrimSpace(stripMinecraftFormatting(raw.Mayor.Name)),
			Perks: mayorPerks,
		},
		ActivePerks: mayorPerks,
	}

	if raw.Mayor.Minister != nil {
		ministerPerk := normalizePerk(raw.Mayor.Minister.Perk)
		ministerPerk.Minister = true

		state.Minister = &Minister{
			Key:  strings.TrimSpace(raw.Mayor.Minister.Key),
			Name: strings.TrimSpace(stripMinecraftFormatting(raw.Mayor.Minister.Name)),
			Perk: ministerPerk,
		}
		state.ActivePerks = appendUniquePerk(state.ActivePerks, ministerPerk)
	}

	if raw.Mayor.Election != nil {
		state.ElectedFromElection = normalizeElection(raw.Mayor.Election)
	}

	if raw.Current != nil {
		state.CurrentElection = normalizeElection(raw.Current)
	}

	return state
}

func normalizeElection(raw *hypixel.Election) *Election {
	if raw == nil {
		return nil
	}

	candidates := make([]Candidate, 0, len(raw.Candidates))
	for _, candidate := range raw.Candidates {
		candidates = append(candidates, Candidate{
			Key:   strings.TrimSpace(candidate.Key),
			Name:  strings.TrimSpace(stripMinecraftFormatting(candidate.Name)),
			Perks: normalizePerks(candidate.Perks),
			Votes: candidate.Votes,
		})
	}

	return &Election{
		Year:       raw.Year,
		Candidates: candidates,
	}
}

func normalizePerks(raw []hypixel.Perk) []Perk {
	perks := make([]Perk, 0, len(raw))
	for _, perk := range raw {
		perks = append(perks, normalizePerk(perk))
	}
	return perks
}

func normalizePerk(raw hypixel.Perk) Perk {
	return Perk{
		Name:        strings.TrimSpace(stripMinecraftFormatting(raw.Name)),
		Description: strings.TrimSpace(stripMinecraftFormatting(raw.Description)),
		Minister:    raw.Minister,
	}
}

func appendUniquePerk(perks []Perk, perk Perk) []Perk {
	for _, existing := range perks {
		if strings.EqualFold(existing.Name, perk.Name) {
			return perks
		}
	}
	return append(perks, perk)
}

func stripMinecraftFormatting(value string) string {
	var builder strings.Builder
	skipNext := false

	for _, r := range value {
		if skipNext {
			skipNext = false
			continue
		}

		if r == '§' {
			skipNext = true
			continue
		}

		builder.WriteRune(r)
	}

	return builder.String()
}
