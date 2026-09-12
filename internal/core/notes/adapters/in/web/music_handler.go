package web

import (
	"html/template"
	"net/http"
	"strings"

	"adytum/internal/view"
)

type MusicSubItem struct {
	Title    string
	Tag      string
	Summary  string
	ReadTime string
}

type MusicTopicData struct {
	BadgeBg     string
	BadgeText   string
	IconSVG     template.HTML
	CategoryTag string
	Title       string
	Description string
	GuideCount  int
	CardCount   int
	AudioCount  int
	SubItems    []MusicSubItem
}

type MusicPageData struct {
	Title      string
	Page       string
	MusicTopic MusicTopicData
}

type MusicDemoHandler struct {
	renderer *view.Renderer
}

func NewMusicDemoHandler(renderer *view.Renderer) *MusicDemoHandler {
	return &MusicDemoHandler{
		renderer: renderer,
	}
}

func (h *MusicDemoHandler) SecondaryNav(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.Render(w, "secondary-nav-music", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *MusicDemoHandler) MusicIndex(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/demo/music/guitare", http.StatusSeeOther)
}

func (h *MusicDemoHandler) TopicDetail(w http.ResponseWriter, r *http.Request) {
	topic := strings.ToLower(strings.TrimPrefix(r.URL.Path, "/demo/music/"))
	topic = strings.TrimSpace(topic)

	topicData := getTopicData(topic)

	if isHTMXRequest(r) {
		if err := h.renderer.Render(w, "music-topic-detail", topicData); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	data := MusicPageData{
		Title:      topicData.Title + " | Connaissances Adytum",
		Page:       "music-topic",
		MusicTopic: topicData,
	}
	if err := h.renderer.Render(w, "home", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func getTopicData(topic string) MusicTopicData {
	switch topic {
	case "synthe":
		return MusicTopicData{
			BadgeBg:     "bg-purple-50",
			BadgeText:   "text-purple-600",
			CategoryTag: "Synthèse & Sound Design",
			Title:       "Synthétiseurs & Création Sonore",
			Description: "Synthèse soustractive, synthèse FM, modulation LFO, filtres résonants et enveloppes ADSR.",
			GuideCount:  19,
			CardCount:   32,
			AudioCount:  12,
			IconSVG: template.HTML(`<svg class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
				<path stroke-linecap="round" stroke-linejoin="round" d="M4 6a2 2 0 012-2h12a2 2 0 012 2v12a2 2 0 01-2 2H6a2 2 0 01-2-2V6z M9 4v8 M15 4v8" />
			</svg>`),
			SubItems: []MusicSubItem{
				{
					Title:    "Architecture soustractive : VCO, VCF, VCA",
					Tag:      "Fondamentaux",
					Summary:  "Formes d'ondes fondamentales, filtrage passe-bas résonant et modulations d'amplitude.",
					ReadTime: "14 min",
				},
				{
					Title:    "Conception de basses percutantes et leads",
					Tag:      "Sound Design",
					Summary:  "Accordage fin, sous-oscillateur, saturation d'entrée et enveloppes de filtre rapides.",
					ReadTime: "18 min",
				},
				{
					Title:    "Modulation FM à deux opérateurs",
					Tag:      "Avancé",
					Summary:  "Rapport de fréquence porteuse/modulante et génération de timbres métalliques riches.",
					ReadTime: "22 min",
				},
				{
					Title:    "Patches classiques : nappes et cuivres analogiques",
					Tag:      "Pratique",
					Summary:  "Utilisation du chorus analogique stéréo, temps d'attaque progressif et nuance vélocité.",
					ReadTime: "10 min",
				},
			},
		}
	case "piano":
		return MusicTopicData{
			BadgeBg:     "bg-emerald-50",
			BadgeText:   "text-emerald-600",
			CategoryTag: "Claviers & Harmonie",
			Title:       "Piano & Harmonie Clavier",
			Description: "Lecture de partition, voicings jazz, accords enrichis et indépendance des deux mains.",
			GuideCount:  22,
			CardCount:   40,
			AudioCount:  8,
			IconSVG: template.HTML(`<svg class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
				<path stroke-linecap="round" stroke-linejoin="round" d="M3 10h18M3 14h18m-9-4v8m-4-8v8m8-8v8M4 6h16a1 1 0 011 1v10a1 1 0 01-1 1H4a1 1 0 01-1-1V7a1 1 0 011-1z" />
			</svg>`),
			SubItems: []MusicSubItem{
				{
					Title:    "Accords enrichis : 7e, 9e et substitutions",
					Tag:      "Harmonie",
					Summary:  "Extensions harmoniques, voicings drop 2 et substitutions tritoniques en contexte musical.",
					ReadTime: "16 min",
				},
				{
					Title:    "Indépendance main gauche et walking bass",
					Tag:      "Jazz",
					Summary:  "Progression II-V-I, walking bass en noires et syncopes mélodiques main droite.",
					ReadTime: "14 min",
				},
				{
					Title:    "Exercices Hanon pour la vélocité et l'égalité",
					Tag:      "Technique",
					Summary:  "Passage de pouce fluide, régularité dynamique et décontraction musculaire des poignets.",
					ReadTime: "12 min",
				},
				{
					Title:    "Gestion expressive de la pédale forte",
					Tag:      "Nuance",
					Summary:  "Changements de pédale synchronisés après l'attaque pour lier sans brouiller l'harmonie.",
					ReadTime: "9 min",
				},
			},
		}
	case "amplis":
		return MusicTopicData{
			BadgeBg:     "bg-amber-50",
			BadgeText:   "text-amber-600",
			CategoryTag: "Matériel & Électronique",
			Title:       "Amplificateurs & Pédales d'Effets",
			Description: "Circuits à lampes, chaînage de pédales d'effets, égalisation et captation microphonique.",
			GuideCount:  16,
			CardCount:   24,
			AudioCount:  15,
			IconSVG: template.HTML(`<svg class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
				<path stroke-linecap="round" stroke-linejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" />
			</svg>`),
			SubItems: []MusicSubItem{
				{
					Title:    "Chaîne d'effets optimale : Gain, Modulations, Temporel",
					Tag:      "Signal",
					Summary:  "Ordre classique des pédales et boucle d'effets FX Loop pour les effets de retard et de réverbération.",
					ReadTime: "11 min",
				},
				{
					Title:    "Overdrive vs Fuzz vs Distortion",
					Tag:      "Saturation",
					Summary:  "Clipping symétrique vs asymétrique, diodes germanium vs silicium et dynamique sous les doigts.",
					ReadTime: "13 min",
				},
				{
					Title:    "Préamplification à lampes et étage de puissance",
					Tag:      "Matériel",
					Summary:  "Différences sonores entre 12AX7, EL84 et 6L6, seuil de compression et réserve de dynamique (headroom).",
					ReadTime: "20 min",
				},
				{
					Title:    "Captation studio : placement du micro dynamique",
					Tag:      "Studio",
					Summary:  "Positionnement du Shure SM57 (axe vs bord du cône) et gestion de l'effet de proximité.",
					ReadTime: "10 min",
				},
			},
		}
	case "batterie":
		return MusicTopicData{
			BadgeBg:     "bg-rose-50",
			BadgeText:   "text-rose-600",
			CategoryTag: "Percussions & Rythmique",
			Title:       "Batterie & Entraînement Rythmique",
			Description: "Rudiments, indépendance 4 membres, grooves funk/rock et régularité métronomique.",
			GuideCount:  18,
			CardCount:   30,
			AudioCount:  10,
			IconSVG: template.HTML(`<svg class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
				<path stroke-linecap="round" stroke-linejoin="round" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
			</svg>`),
			SubItems: []MusicSubItem{
				{
					Title:    "Les 40 rudiments essentiels : roulés et moulins",
					Tag:      "Rudiments",
					Summary:  "Single stroke roll, paradiddle et flams appliqués sur pad d'entraînement avec décomposition.",
					ReadTime: "15 min",
				},
				{
					Title:    "Indépendance charleston pied gauche et grosse caisse",
					Tag:      "Coordination",
					Summary:  "Maintien du tempo au pied gauche tout en articulant des figures syncopées à la grosse caisse.",
					ReadTime: "14 min",
				},
				{
					Title:    "Grooves funk : ghost notes et accents de caisse claire",
					Tag:      "Groove",
					Summary:  "Contrôle dynamique des notes fantômes pour donner du rebond et du relief au rythme.",
					ReadTime: "12 min",
				},
				{
					Title:    "Mesures asymétriques : jouer en 5/4 et 7/8",
					Tag:      "Métrique",
					Summary:  "Découpage des mesures en pulsations 3+2 et 4+3 pour une aisance rythmique naturelle.",
					ReadTime: "16 min",
				},
			},
		}
	default: // "guitare"
		return MusicTopicData{
			BadgeBg:     "bg-indigo-50",
			BadgeText:   "text-indigo-600",
			CategoryTag: "Instruments à cordes",
			Title:       "Guitare & Pratique Instrumentale",
			Description: "Notions techniques, gammes, arpèges, tablatures et réglages de lutherie pour guitaristes.",
			GuideCount:  14,
			CardCount:   28,
			AudioCount:  6,
			IconSVG: template.HTML(`<svg class="h-8 w-8" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8">
				<path stroke-linecap="round" stroke-linejoin="round" d="M9 19V6l12-3v13M9 19c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zm12 0c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zM9 10l12-3" />
			</svg>`),
			SubItems: []MusicSubItem{
				{
					Title:    "Gammes pentatoniques et modes majeurs",
					Tag:      "Harmonie",
					Summary:  "Visualisation des 5 positions du manche, intervalles et application sur des grilles d'improvisation.",
					ReadTime: "12 min",
				},
				{
					Title:    "Accords barrés et transitions fluides",
					Tag:      "Technique",
					Summary:  "Positionnement du pouce, optimisation de la pression et propreté de l'attaque des cordes.",
					ReadTime: "8 min",
				},
				{
					Title:    "Réglage de l'action et intonation",
					Tag:      "Lutherie",
					Summary:  "Ajustement du truss-rod, hauteur des pontets au chevalet et justesse des harmoniques à la 12e case.",
					ReadTime: "15 min",
				},
				{
					Title:    "Exercices d'indépendance et vélocité",
					Tag:      "Routine",
					Summary:  "Séquences chromatiques au métronome pour développer l'endurance et la synchronisation des mains.",
					ReadTime: "10 min",
				},
			},
		}
	}
}
