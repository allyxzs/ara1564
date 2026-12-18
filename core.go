package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

type Work struct {
	Title         string `json:"title"`
	Type          string `json:"type"`
	Year          int    `json:"year"`
	License       string `json:"license"`
	Collaborators int    `json:"collaborators"`
	Agreement     bool   `json:"collaboration_agreement"`
	Published     bool   `json:"published"`
	Notice        bool   `json:"license_notice"`
}
type Input struct {
	Creator string `json:"creator"`
	Works   []Work `json:"works"`
}
type LicenseInfo struct {
	Name        string `json:"name"`
	Commercial  bool   `json:"commercial_use"`
	Derivatives bool   `json:"derivatives"`
	Attribution bool   `json:"attribution_required"`
	ShareAlike  bool   `json:"share_alike"`
	Permissive  int    `json:"permissiveness"`
	Summary     string `json:"summary"`
}

// Simplified educational summaries — always read the full license text.
var licenses = map[string]LicenseInfo{
	"cc0":                 {"CC0 (public domain dedication)", true, true, false, false, 100, "As close to public domain as the tool allows; no attribution legally required."},
	"cc-by":               {"CC BY", true, true, true, false, 85, "Share and adapt, even commercially, with credit."},
	"cc-by-sa":            {"CC BY-SA", true, true, true, true, 70, "Share and adapt with credit; derivatives under the same license."},
	"cc-by-nc":            {"CC BY-NC", false, true, true, false, 55, "Share and adapt non-commercially, with credit."},
	"cc-by-nd":            {"CC BY-ND", true, false, true, false, 45, "Share unchanged, even commercially, with credit; no derivatives."},
	"cc-by-nc-sa":         {"CC BY-NC-SA", false, true, true, true, 40, "Non-commercial sharing/adaptation with credit, same license."},
	"cc-by-nc-nd":         {"CC BY-NC-ND", false, false, true, false, 25, "Non-commercial sharing unchanged, with credit."},
	"all-rights-reserved": {"All rights reserved", false, false, false, false, 5, "No use beyond what the law allows without permission."},
}

func demoInput() Input {
	return Input{Creator: "Lia Prado (fictional)", Works: []Work{
		{"Maré Baixa — photo series", "photography", 2024, "cc-by", 0, true, true, true},
		{"Guia de Plantas do Bairro", "text", 2025, "cc-by-sa", 2, true, true, true},
		{"Single: Rua de Vidro", "music", 2026, "all-rights-reserved", 1, false, true, true},
		{"Ilustrações do Caderno Azul", "illustration", 2023, "cc-by-nc", 0, true, true, false},
		{"Protótipo de jogo — Maré", "software", 2026, "", 3, false, false, false},
	}}
}

func flagsFor(w Work) []string {
	var f []string
	if w.Collaborators > 0 && !w.Agreement {
		f = append(f, "collab_agreement")
	}
	if _, ok := licenses[w.License]; !ok {
		f = append(f, "choose_license")
	}
	if w.Published && !w.Notice {
		f = append(f, "add_notice")
	}
	return f
}

func Guide(in Input) (Result, error) {
	if len(in.Works) == 0 {
		return Result{}, fmt.Errorf("works must not be empty")
	}
	type row struct {
		Work  Work        `json:"work"`
		Info  LicenseInfo `json:"license_info"`
		Flags []string    `json:"flags"`
	}
	rows := []row{}
	open, flags, permSum, permN := 0, 0, 0, 0
	actionSet := map[string]bool{}
	for _, w := range in.Works {
		if w.Title == "" || w.Year < 1900 || w.Year > 2100 || w.Collaborators < 0 {
			return Result{}, fmt.Errorf("each work needs title, sane year and collaborators >= 0")
		}
		info, ok := licenses[w.License]
		if !ok {
			info = LicenseInfo{Name: "No license stated", Permissive: 0,
				Summary: "Without a stated license, others generally must ask permission; choose one explicitly."}
		} else {
			permSum += info.Permissive
			permN++
			if w.License != "all-rights-reserved" {
				open++
			}
		}
		fl := flagsFor(w)
		flags += len(fl)
		for _, x := range fl {
			actionSet[x] = true
		}
		rows = append(rows, row{w, info, fl})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Info.Permissive > rows[j].Info.Permissive })
	items := []Item{}
	for _, r := range rows {
		tag := "ok"
		if len(r.Flags) == 1 {
			tag = "attention"
		} else if len(r.Flags) > 1 {
			tag = "risk"
		}
		items = append(items, Item{Label: r.Work.Title, TagKey: tag,
			Value: r.Info.Name, Note: r.Info.Summary, Pct: float64(r.Info.Permissive)})
	}
	mean := 0.0
	if permN > 0 {
		mean = float64(permSum) / float64(permN)
	}
	actions := []string{}
	for _, k := range []string{"collab_agreement", "choose_license", "add_notice"} {
		if actionSet[k] {
			actions = append(actions, k)
		}
	}
	actions = append(actions, "keep_proofs", "read_license", "professional_advice")
	summary := fmt.Sprintf("%s · %d works · %d open licenses · %d risk flags · mean permissiveness %.0f/100",
		in.Creator, len(in.Works), open, flags, math.Round(mean))
	return Result{
		KPIs: []KPI{{"k_works", fmt.Sprintf("%d", len(in.Works))}, {"k_open", fmt.Sprintf("%d", open)},
			{"k_flags", fmt.Sprintf("%d", flags)}, {"k_perm", fmt.Sprintf("%.0f", math.Round(mean))}},
		Items: items, Actions: actions, Summary: summary, Details: rows,
	}, nil
}

func AnalyzeJSON(raw []byte) (Result, error) {
	var in Input
	if err := json.Unmarshal(raw, &in); err != nil {
		return Result{}, fmt.Errorf("invalid JSON: %w", err)
	}
	return Guide(in)
}
func DemoResult() (Result, error) { return Guide(demoInput()) }
func ChartItems() []ChartItem {
	r, _ := DemoResult()
	out := []ChartItem{}
	for _, it := range r.Items {
		out = append(out, ChartItem{Label: it.Label, Value: it.Pct, Text: fmt.Sprintf("%.0f", it.Pct)})
	}
	return out
}
