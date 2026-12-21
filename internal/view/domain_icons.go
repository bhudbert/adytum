package view

import (
	"fmt"
	"html"
	"html/template"
	"strings"
)

// DomainIconOption décrit une icône SVG monochrome thématique disponible pour les domaines de connaissances.
type DomainIconOption struct {
	Key   string
	Label string
	Paths string
}

var domainIconCatalog = []DomainIconOption{
	{
		Key:   "book",
		Label: "Livre / Manuel",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />`,
	},
	{
		Key:   "code",
		Label: "Code / Développement",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4" />`,
	},
	{
		Key:   "terminal",
		Label: "Terminal / Système",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />`,
	},
	{
		Key:   "cloud",
		Label: "Cloud / DevOps",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M3 15a4 4 0 004 4h9a5 5 0 10-.1-9.999 5.002 5.002 0 10-9.78 2.096A4.001 4.001 0 003 15z" />`,
	},
	{
		Key:   "server",
		Label: "Serveurs / Infra",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01" />`,
	},
	{
		Key:   "database",
		Label: "Base de données",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4 7v10c0 2.21 3.582 4 8 4s8-1.79 8-4V7M4 7c0 2.21 3.582 4 8 4s8-1.79 8-4M4 7c0-2.21 3.582-4 8-4s8 1.79 8 4m0 5c0 2.21-3.582 4-8 4s-8-1.79-8-4" />`,
	},
	{
		Key:   "shield",
		Label: "Sécurité / Cyber",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />`,
	},
	{
		Key:   "cpu",
		Label: "Hardware / Électronique",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z" />`,
	},
	{
		Key:   "network",
		Label: "Réseau / Web",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M21 12a9 9 0 01-9 9m9-9a9 9 0 00-9-9m9 9H3m9 9a9 9 0 01-9-9m9 9c1.657 0 3-4.03 3-9s-1.343-9-3-9m0 18c-1.657 0-3-4.03-3-9s1.343-9 3-9m-9 9a9 9 0 019-9" />`,
	},
	{
		Key:   "flask",
		Label: "Sciences / Chimie",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M19.428 15.428a2 2 0 00-1.022-.547l-2.387-.477a6 6 0 00-3.86.517l-.318.158a6 6 0 01-3.86.517L6.05 15.21a2 2 0 00-1.806.547M8 4h8l-1 1v5.172a2 2 0 00.586 1.414l5 5c1.26 1.26.367 3.414-1.415 3.414H4.828c-1.782 0-2.674-2.154-1.414-3.414l5-5A2 2 0 009 10.172V5L8 4z" />`,
	},
	{
		Key:   "brain",
		Label: "IA / Psychologie / Idées",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M9.663 17h4.673M12 3v1m6.364 1.636l-.707.707M21 12h-1M4 12H3m3.343-5.657l-.707-.707m2.828 9.9a5 5 0 117.072 0l-.548.547A3.374 3.374 0 0014 18.469V19a2 2 0 11-4 0v-.531c0-.895-.356-1.754-.988-2.386l-.548-.547z" />`,
	},
	{
		Key:   "music",
		Label: "Musique / Audio",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M9 19V6l12-3v13M9 19c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zm12-3c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zM9 10l12-3" />`,
	},
	{
		Key:   "palette",
		Label: "Art / Design",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M7 21a4 4 0 01-4-4V5a2 2 0 012-2h4a2 2 0 012 2v12a4 4 0 01-4 4zm0 0h12a2 2 0 002-2v-4a2 2 0 00-2-2h-2.343M11 7.343l1.657-1.657a2 2 0 012.828 0l2.829 2.829a2 2 0 010 2.828l-8.486 8.485M7 17h.01" />`,
	},
	{
		Key:   "camera",
		Label: "Photo / Vidéo",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M3 9a2 2 0 012-2h.93a2 2 0 001.664-.89l.812-1.22A2 2 0 0110.07 4h3.86a2 2 0 011.664.89l.812 1.22A2 2 0 0018.07 7H19a2 2 0 012 2v9a2 2 0 01-2 2H5a2 2 0 01-2-2V9z" /><path stroke-linecap="round" stroke-linejoin="round" d="M15 13a3 3 0 11-6 0 3 3 0 016 0z" />`,
	},
	{
		Key:   "building",
		Label: "Architecture / Entreprise",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />`,
	},
	{
		Key:   "scale",
		Label: "Droit / Justice",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M3 6l3 1m0 0l-3 9a5.002 5.002 0 006.001 0M6 7l3 9M6 7l6-2m6 2l3-1m-3 1l-3 9a5.002 5.002 0 006.001 0M18 7l3 9m-3-9l-6-2m0-2v2m0 16V5m0 16H9m3 0h3" />`,
	},
	{
		Key:   "chart",
		Label: "Finance / Data",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M9 19v-6a2 2 0 00-2-2H5a2 2 0 00-2 2v6a2 2 0 002 2h2a2 2 0 002-2zm0 0V9a2 2 0 012-2h2a2 2 0 012 2v10m-6 0a2 2 0 002 2h2a2 2 0 002-2m0 0V5a2 2 0 012-2h2a2 2 0 012 2v14a2 2 0 01-2 2h-2a2 2 0 01-2-2z" />`,
	},
	{
		Key:   "calculator",
		Label: "Maths / Calcul",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M9 7h6m0 10v-3m-3 3h.01M9 17h.01M9 14h.01M12 14h.01M15 11h.01M12 11h.01M9 11h.01M7 21h10a2 2 0 002-2V5a2 2 0 00-2-2H7a2 2 0 00-2 2v14a2 2 0 002 2z" />`,
	},
	{
		Key:   "languages",
		Label: "Langues / Communication",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M3 5h12M9 3v2m1.048 9.5A18.022 18.022 0 016.412 9m6.088 9h7M11 21l5-10 5 10M12.751 5C11.783 10.77 8.07 15.61 3 18.129" />`,
	},
	{
		Key:   "pen",
		Label: "Écriture / Littérature",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />`,
	},
	{
		Key:   "heart",
		Label: "Santé / Bien-être",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4.318 6.318a4.5 4.5 0 000 6.364L12 20.364l7.682-7.682a4.5 4.5 0 00-6.364-6.364L12 7.636l-1.318-1.318a4.5 4.5 0 00-6.364 0z" />`,
	},
	{
		Key:   "leaf",
		Label: "Nature / Écologie",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 21c0-6 3-10 8-12-1 6-4 10-8 12zm0 0c0-5-2.5-8.5-7-10 1 5 3.5 8.5 7 10zm0 0v-7" />`,
	},
	{
		Key:   "wrench",
		Label: "Outils / Mécanique",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.065 2.572c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.572 1.065c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.065-2.572c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z" /><path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />`,
	},
	{
		Key:   "rocket",
		Label: "Innovation / Projets",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M13 10V3L4 14h7v7l9-11h-7z" />`,
	},
	{
		Key:   "graduation",
		Label: "Formation / Cours",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 14l9-5-9-5-9 5 9 5z" /><path stroke-linecap="round" stroke-linejoin="round" d="M12 14l6.16-3.422a12.083 12.083 0 01.665 6.479A11.952 11.952 0 0012 20.055a11.952 11.952 0 00-6.824-2.998 12.078 12.078 0 01.665-6.479L12 14z" />`,
	},
	{
		Key:   "compass",
		Label: "Stratégie / Géographie",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" /><path stroke-linecap="round" stroke-linejoin="round" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />`,
	},
	{
		Key:   "trophy",
		Label: "Sport / Objectifs",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M8 21h8m-4-4v4m-5-17h10v5a5 5 0 01-10 0V4zm0 2H4v2a3 3 0 003 3m10-5h3v2a3 3 0 01-3 3" />`,
	},
	{
		Key:   "briefcase",
		Label: "Métier / Management",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M21 13.255A23.931 23.931 0 0112 15c-3.183 0-6.22-.62-9-1.745M16 6V4a2 2 0 00-2-2h-4a2 2 0 00-2 2v2m4 6h.01M5 20h14a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />`,
	},
	{
		Key:   "home",
		Label: "Maison / Vie pratique",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6" />`,
	},
	{
		Key:   "star",
		Label: "Favori / Général",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M11.049 2.927c.3-.921 1.603-.921 1.902 0l1.519 4.674a1 1 0 00.95.69h4.915c.969 0 1.371 1.24.588 1.81l-3.976 2.888a1 1 0 00-.363 1.118l1.518 4.674c.3.922-.755 1.688-1.538 1.118l-3.976-2.888a1 1 0 00-1.176 0l-3.976 2.888c-.783.57-1.838-.197-1.538-1.118l1.518-4.674a1 1 0 00-.363-1.118l-3.976-2.888c-.784-.57-.38-1.81.588-1.81h4.914a1 1 0 00.951-.69l1.519-4.674z" />`,
	},
	// --- Informatique ---
	{
		Key:   "git",
		Label: "Git / Versioning",
		Paths: `<circle cx="6" cy="6" r="2.5" /><circle cx="18" cy="6" r="2.5" /><circle cx="6" cy="18" r="2.5" /><path stroke-linecap="round" stroke-linejoin="round" d="M6 8.5v7M18 8.5c0 4-3 5.5-12 5.5" />`,
	},
	{
		Key:   "container",
		Label: "Conteneurs / K8s",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M21 16V8a2 2 0 00-1-1.73l-7-4a2 2 0 00-2 0l-7 4A2 2 0 003 8v8a2 2 0 001 1.73l7 4a2 2 0 002 0l7-4A2 2 0 0021 16z" /><path stroke-linecap="round" stroke-linejoin="round" d="M3.27 6.96L12 12.01l8.73-5.05M12 22.08V12" />`,
	},
	{
		Key:   "bug",
		Label: "Debug / Tests",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M8 9a4 4 0 018 0v5a4 4 0 01-8 0V9zM9 5l1.5 1.5M15 5l-1.5 1.5M4 10h4M16 10h4M4 14h4M16 14h4M5 18l3-2M19 18l-3-2" />`,
	},
	{
		Key:   "wifi",
		Label: "Wi-Fi / Réseau sans fil",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M5 12.55a11 11 0 0114.08 0M8.53 16.11a6 6 0 016.95 0M12 20h.01M1.42 9a16 16 0 0121.16 0" />`,
	},
	{
		Key:   "laptop",
		Label: "Ordinateur / Poste",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4 6a2 2 0 012-2h12a2 2 0 012 2v9H4V6zM2 18h20" />`,
	},
	{
		Key:   "smartphone",
		Label: "Mobile / Apps",
		Paths: `<rect x="7" y="2" width="10" height="20" rx="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M12 18h.01" />`,
	},
	{
		Key:   "lock",
		Label: "Crypto / Accès",
		Paths: `<rect x="5" y="11" width="14" height="10" rx="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M8 11V7a4 4 0 118 0v4" />`,
	},
	{
		Key:   "harddrive",
		Label: "Stockage / Disques",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M22 12H2M5.45 5.11L2 12v6a2 2 0 002 2h16a2 2 0 002-2v-6l-3.45-6.89A2 2 0 0016.76 4H7.24a2 2 0 00-1.79 1.11zM6 16h.01M10 16h.01" />`,
	},
	{
		Key:   "bot",
		Label: "Automatisation / Bots",
		Paths: `<rect x="4" y="8" width="16" height="12" rx="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M12 8V4m-2 0h4M9 13h.01M15 13h.01M9 17h6M2 14h2M20 14h2" />`,
	},
	// --- Musique ---
	{
		Key:   "piano",
		Label: "Piano / Clavier",
		Paths: `<rect x="3" y="5" width="18" height="14" rx="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M7 5v8M11 5v8M15 5v8M9 19v-6M13 19v-6M17 19v-6" />`,
	},
	{
		Key:   "guitar",
		Label: "Guitare / Cordes",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M19 3l2 2-6 6M15 11a4.5 4.5 0 11-6.36 6.36A4.5 4.5 0 0115 11zM8.5 15.5l2 2" />`,
	},
	{
		Key:   "mic",
		Label: "Chant / Micro",
		Paths: `<rect x="9" y="2" width="6" height="11" rx="3" /><path stroke-linecap="round" stroke-linejoin="round" d="M5 10a7 7 0 0014 0M12 17v4M8 21h8" />`,
	},
	{
		Key:   "headphones",
		Label: "Casque / Écoute",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M3 18v-6a9 9 0 0118 0v6" /><path stroke-linecap="round" stroke-linejoin="round" d="M21 19a2 2 0 01-2 2h-1a2 2 0 01-2-2v-3a2 2 0 012-2h3v5zM3 19a2 2 0 002 2h1a2 2 0 002-2v-3a2 2 0 00-2-2H3v5z" />`,
	},
	{
		Key:   "vinyl",
		Label: "Vinyle / Discographie",
		Paths: `<circle cx="12" cy="12" r="9" /><circle cx="12" cy="12" r="2.5" /><path stroke-linecap="round" stroke-linejoin="round" d="M12 6a6 6 0 016 6" />`,
	},
	{
		Key:   "sliders",
		Label: "MAO / Mixage",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4 21v-7M4 10V3M12 21v-9M12 8V3M20 21v-5M20 12V3M1 14h6M9 8h6M17 16h6" />`,
	},
	{
		Key:   "speaker",
		Label: "Son / Enceinte",
		Paths: `<rect x="5" y="2" width="14" height="20" rx="2" /><circle cx="12" cy="14" r="4" /><path stroke-linecap="round" stroke-linejoin="round" d="M12 6h.01" />`,
	},
	{
		Key:   "waveform",
		Label: "Acoustique / Onde",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M3 12h2M7 8v8M11 4v16M15 7v10M19 10v4M21 12h0" />`,
	},
	// --- Bricolage & Atelier ---
	{
		Key:   "hammer",
		Label: "Marteau / Atelier",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M14 4l6 6-2 2-6-6 2-2zM12 6L9 3 4 8l3 3M13 11l-8 8a1.4 1.4 0 002 2l8-8" />`,
	},
	{
		Key:   "spanner",
		Label: "Clé / Dépannage",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M14.7 6.3a1 1 0 000 1.4l1.6 1.6a1 1 0 001.4 0l3.77-3.77a6 6 0 01-7.94 7.94l-6.91 6.91a2.12 2.12 0 01-3-3l6.91-6.91a6 6 0 017.94-7.94l-3.76 3.76z" />`,
	},
	{
		Key:   "ruler",
		Label: "Mesure / Plans",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M21 7l-4-4L3 17l4 4L21 7zM14 6l2 2M11 9l2 2M8 12l2 2" />`,
	},
	{
		Key:   "plug",
		Label: "Électricité / Câblage",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 22v-5M9 7V2M15 7V2M6 7h12v4a6 6 0 01-12 0V7z" />`,
	},
	{
		Key:   "droplet",
		Label: "Plomberie / Eau",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 2.69l5.66 5.66a8 8 0 11-11.31 0z" />`,
	},
	{
		Key:   "paint_roller",
		Label: "Peinture / Finitions",
		Paths: `<rect x="3" y="3" width="14" height="6" rx="1.5" /><path stroke-linecap="round" stroke-linejoin="round" d="M17 6h2a2 2 0 012 2v2a2 2 0 01-2 2h-7v3M10 15h4v6h-4v-6z" />`,
	},
	{
		Key:   "bricks",
		Label: "Maçonnerie / Travaux",
		Paths: `<rect x="3" y="4" width="18" height="16" rx="1" /><path stroke-linecap="round" stroke-linejoin="round" d="M3 10h18M3 15h18M12 4v6M8 10v5M16 10v5M12 15v5" />`,
	},
	{
		Key:   "wood",
		Label: "Bois / Menuiserie",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4 20l16-16M8 20l12-12M4 16L16 4M12 20l8-8M4 12l8-8" />`,
	},
	{
		Key:   "guitar_acoustic",
		Label: "Guitare acoustique",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M18.5 3.5l2 2-2 2-1.5-1.5-4.2 4.2a3 3 0 01.7 3.2c-.3.9.2 1.8.8 2.4a4.2 4.2 0 11-5.9-5.9c.6.6 1.5 1.1 2.4.8a3 3 0 013.2.7l4.2-4.2L16.5 5.5l2-2z" /><circle cx="9.2" cy="14.8" r="1.3" /><path stroke-linecap="round" stroke-linejoin="round" d="M6.8 17.2l1.6-1.6" />`,
	},
	{
		Key:   "drums",
		Label: "Batterie / Percussions",
		Paths: `<ellipse cx="12" cy="11" rx="8" ry="3" /><path stroke-linecap="round" stroke-linejoin="round" d="M4 11v6c0 1.66 3.58 3 8 3s8-1.34 8-3v-6M8 13.7v5.8M16 13.7v5.8M5 3l6 6M19 3l-6 6" />`,
	},
	// --- Véhicules & Mobilité ---
	{
		Key:   "car",
		Label: "Voiture / Auto",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M5 17H3v-5l2-5h14l2 5v5h-2M5 17a2 2 0 104 0 2 2 0 00-4 0zm10 0a2 2 0 104 0 2 2 0 00-4 0zm-6 0h6M3 12h18" />`,
	},
	{
		Key:   "truck",
		Label: "Camion / Utilitaire",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M1 3h14v13H1V3zm14 5h4l4 4v4h-8V8z" /><circle cx="5.5" cy="18.5" r="2.5" /><circle cx="18.5" cy="18.5" r="2.5" />`,
	},
	{
		Key:   "motorcycle",
		Label: "Moto / Deux-roues",
		Paths: `<circle cx="5.5" cy="16.5" r="3" /><circle cx="18.5" cy="16.5" r="3" /><path stroke-linecap="round" stroke-linejoin="round" d="M5.5 16.5L10 11h4l2.5-3.5M14 7.5h3.5M18.5 16.5L15.5 10M8.5 16.5h4.5l2-3.5" />`,
	},
	{
		Key:   "bicycle",
		Label: "Vélo / Cyclisme",
		Paths: `<circle cx="5.5" cy="16.5" r="3.5" /><circle cx="18.5" cy="16.5" r="3.5" /><path stroke-linecap="round" stroke-linejoin="round" d="M5.5 16.5l4-7.5h5l4 7.5M12 16.5L9.5 9M8 9h3M15.5 6.5h2.5l-1 2.5" />`,
	},
	{
		Key:   "roller",
		Label: "Roller / Patins",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M5 5h6v6l5 1.5a2 2 0 011.5 1.9V16H4V6a1 1 0 011-1z" /><circle cx="6.5" cy="19" r="1.5" /><circle cx="11.5" cy="19" r="1.5" /><circle cx="16.5" cy="19" r="1.5" />`,
	},
	{
		Key:   "scooter",
		Label: "Trottinette / Mobilité",
		Paths: `<circle cx="6" cy="18" r="2" /><circle cx="18" cy="18" r="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M8 18h7l2.5-11H15M17.5 16l.5 2" />`,
	},
	{
		Key:   "plane",
		Label: "Avion / Aviation",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M21 16v-2l-8-5V3.5a1.5 1.5 0 00-3 0V9l-8 5v2l8-2.5V19l-2 1.5V22l3.5-1 3.5 1v-1.5L13 19v-5.5l8 2.5z" />`,
	},
	{
		Key:   "boat",
		Label: "Bateau / Nautisme",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 3v11M12 4l6 8h-6M3 15h18l-2 4H5l-2-4zM3 21c2 0 3-1 4.5-1s2.5 1 4.5 1 3-1 4.5-1 2.5 1 4.5 1" />`,
	},
	// --- Bricolage & Matériaux (complément) ---
	{
		Key:   "drill",
		Label: "Perceuse / Visseuse",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M14 6H5a2 2 0 00-2 2v3a2 2 0 002 2h9V6zM14 8h3v3h-3M17 9.5h4M7 13l-1.5 7h3.5l1.5-7M9 16h3" />`,
	},
	{
		Key:   "pipe",
		Label: "Tuyau / Raccord",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4 5h6v5a4 4 0 004 4h5v6h-5a10 10 0 01-10-10V5zM3 5h8M19 13v8" />`,
	},
	{
		Key:   "tube",
		Label: "Tube / Colle / Mastic",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M15 4l5 5-9 9-5-5 9-9zM6 13l-2.5 5.5a1 1 0 001.3 1.3L10 17M17 2l5 5" />`,
	},
	{
		Key:   "saw",
		Label: "Scie / Découpe",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4 16l12-12 4 4-2 2-1.5-.5-.5 2-2-.5-.5 2-2-.5-.5 2-2-.5-.5 2L4 16zM4 16l-1 4 4-1" />`,
	},
	{
		Key:   "screwdriver",
		Label: "Tournevis / Montage",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M14.5 9.5l-9 9a2 2 0 01-2.8-2.8l9-9M14.5 9.5l4-4 1.5-3 2 2-3 1.5-4 4" />`,
	},
	{
		Key:   "nut_bolt",
		Label: "Visserie / Écrou",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 3l7.8 4.5v9L12 21l-7.8-4.5v-9L12 3z" /><circle cx="12" cy="12" r="3" />`,
	},
	{
		Key:   "ladder",
		Label: "Échelle / Chantier",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M8 3v18M16 3v18M8 7h8M8 12h8M8 17h8" />`,
	},
	{
		Key:   "brush",
		Label: "Pinceau / Finition",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M18.5 3.5a2.1 2.1 0 013 3L12 16l-4 1 1-4 9.5-9.5zM8 17c-1.5 0-3 1-3 3 2.5 0 4.5-.5 5-2.5" />`,
	},
	// --- Sélection Lucide Icons ---
	{
		Key:   "lucide_wrench",
		Label: "Clé plate (Lucide)",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M14.7 6.3a1 1 0 000 1.4l1.6 1.6a1 1 0 001.4 0l3.77-3.77a6 6 0 01-7.94 7.94l-6.91 6.91a2.12 2.12 0 01-3-3l6.91-6.91a6 6 0 017.94-7.94l-3.76 3.76z" />`,
	},
	{
		Key:   "lucide_drum",
		Label: "Tambour (Lucide)",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M2 2l8 8M22 2l-8 8" /><ellipse cx="12" cy="9" rx="10" ry="5" /><path stroke-linecap="round" stroke-linejoin="round" d="M7 13.4v7.9M12 14v8M17 13.4v7.9M2 9v8a10 5 0 0020 0V9" />`,
	},
	{
		Key:   "lucide_guitar",
		Label: "Guitare (Lucide)",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M11.9 12.1a2 2 0 00-2.8 0l-1.5 1.5a4 4 0 01-5.6-5.6l1.5-1.5a2 2 0 000-2.8M18 3l3 3-2 2-3-3 2-2zM16 5l-5.5 5.5M6 15l3 3" /><path stroke-linecap="round" stroke-linejoin="round" d="M10.5 10.5c1.5-1.5 4-1.5 5.5 0s1.5 4 0 5.5l-2 2a4.5 4.5 0 01-6.4-6.4l2-2z" />`,
	},
	{
		Key:   "cable",
		Label: "Câble / Connectique",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M17 21v-2a1 1 0 01-1-1v-1a2 2 0 012-2h2a2 2 0 012 2v1a1 1 0 01-1 1M19 15V6.5a1 1 0 00-7 0v11a1 1 0 01-7 0V9M21 21v-2h-4M3 5h4V3M7 5a1 1 0 011 1v1a2 2 0 01-2 2H4a2 2 0 01-2-2V6a1 1 0 011-1V3" />`,
	},
	{
		Key:   "lucide_hammer",
		Label: "Marteau (Lucide)",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M15 12l-8.37 8.37a1 1 0 11-3-3L12 9M18 15l4-4M21.5 11.5l-1.91-1.91A2 2 0 0119 8.17V7l-2.26-2.26a6 6 0 00-4.2-1.74H9l.92.82A6.16 6.16 0 0112 8.4V10l2 2h1.17a2 2 0 011.42.59L18.5 14.5" />`,
	},
	{
		Key:   "bike",
		Label: "Vélo (Lucide)",
		Paths: `<circle cx="18.5" cy="17.5" r="3.5" /><circle cx="5.5" cy="17.5" r="3.5" /><circle cx="15" cy="5" r="1" /><path stroke-linecap="round" stroke-linejoin="round" d="M12 17.5V14l-3-3 4-3 2 3h2" />`,
	},
	{
		Key:   "footprints",
		Label: "Pas / Randonnée",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4 16v-2.38C4 11.5 2.97 10.5 3 8c.03-2.72 1.49-6 4.5-6C9.37 2 10 3.8 10 5.5c0 3.11-2 5.66-2 8.68V16a2 2 0 11-4 0zM20 20v-2.38c0-2.12 1.03-3.12 1-5.62-.03-2.72-1.49-6-4.5-6C14.63 6 14 7.8 14 9.5c0 3.11 2 5.66 2 8.68V20a2 2 0 104 0zM16 17h4M4 13h4" />`,
	},
	{
		Key:   "trowel",
		Label: "Truelle / Maçonnerie",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M15 3l6 6-9 7-4-4 7-9zM8 12l-2.5 2.5a2 2 0 000 2.8l1.2 1.2a2 2 0 002.8 0L12 16M5.5 17.5L3 20" />`,
	},
	{
		Key:   "hand_truck",
		Label: "Diable / Manutention",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M4 3h3l3 14h9M9 9h7v6H10" /><circle cx="9.5" cy="19.5" r="2" />`,
	},
	{
		Key:   "metronome",
		Label: "Métronome",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M6 21L10 3h4l4 18H6zM12 17l5-10M15.5 10l1.5.8M8 17h8" />`,
	},
	{
		Key:   "ship_wheel",
		Label: "Barre / Gouvernail",
		Paths: `<circle cx="12" cy="12" r="8" /><circle cx="12" cy="12" r="2.5" /><path stroke-linecap="round" stroke-linejoin="round" d="M12 2v7.5M12 14.5V22M2 12h7.5M14.5 12H22M4.93 4.93l5.3 5.3M13.77 13.77l5.3 5.3M19.07 4.93l-5.3 5.3M10.23 13.77l-5.3 5.3" />`,
	},
	{
		Key:   "layers",
		Label: "Couches / Architecture",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 2L2 7l10 5 10-5-10-5zM2 17l10 5 10-5M2 12l10 5 10-5" />`,
	},
	{
		Key:   "sparkles",
		Label: "Étincelles / Inspiration",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M9.94 15.5A2 2 0 008.5 14.06l-6.14-1.58a.5.5 0 010-.96L8.5 9.94A2 2 0 009.94 8.5l1.58-6.14a.5.5 0 01.96 0L14.06 8.5a2 2 0 001.44 1.44l6.14 1.58a.5.5 0 010 .96l-6.14 1.58a2 2 0 00-1.44 1.44l-1.58 6.14a.5.5 0 01-.96 0L9.94 15.5zM20 3v4M22 5h-4M4 17v2M5 18H3" />`,
	},
	{
		Key:   "lucide_piano",
		Label: "Piano (Lucide)",
		Paths: `<rect x="2" y="4" width="20" height="16" rx="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M6 4v9M10 4v9M14 4v9M18 4v9M8 20v-7M12 20v-7M16 20v-7" />`,
	},
	{
		Key:   "cassette_tape",
		Label: "Cassette audio",
		Paths: `<rect x="2" y="4" width="20" height="16" rx="2" /><circle cx="8" cy="10" r="2" /><circle cx="16" cy="10" r="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M8 12h8M6 20l1.7-2.9A2 2 0 019.4 16h5.2a2 2 0 011.7 1.1L18 20" />`,
	},
	{
		Key:   "blender",
		Label: "Mixeur / Blender",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M7 3h10l-1.5 11h-7L7 3zM5 3h14M16.5 7H19a2 2 0 012 2v1a2 2 0 01-2 2h-3M7 14h10l1.5 6H5.5L7 14zM12 17h.01" />`,
	},
	{
		Key:   "plant_pot",
		Label: "Plante en pot",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M7 14h10l-1.5 7h-7L7 14zM6 14h12M12 14V8M12 9C12 6 9.5 4 6.5 4c0 3 2.5 5 5.5 5zM12 10c0-3 2.5-5 5.5-5 0 3-2.5 5-5.5 5z" />`,
	},
	{
		Key:   "screw",
		Label: "Vis / Fixation",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M6 5h12l-2 3H8L6 5zM12 5V3M9.5 8v10l2.5 3 2.5-3V8M9.5 11l5-1M9.5 14l5-1M9.5 17l5-1" />`,
	},
	{
		Key:   "steering_wheel",
		Label: "Volant / Conduite",
		Paths: `<circle cx="12" cy="12" r="9" /><circle cx="12" cy="12" r="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M3.5 10h6.7M13.8 10h6.7M12 14v7" />`,
	},
	{
		Key:   "lucide_screwdriver",
		Label: "Tournevis (Lucide)",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M18.5 3.5l2 2-3.5 3.5-2-2 3.5-3.5zM15 7l-6.5 6.5M5.5 13.5l5 5-4 2.5a1.5 1.5 0 01-2.1-2.1l2.5-4z" />`,
	},
	{
		Key:   "chart_radar",
		Label: "Graphique radar",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 2l8.5 6.2-3.3 10.3H6.8L3.5 8.2 12 2zM12 7l4.5 3.3-1.7 5.2H9.2l-1.7-5.2L12 7zM12 2v10M20.5 8.2L12 12M17.2 18.5L12 12M6.8 18.5L12 12M3.5 8.2L12 12" />`,
	},
	{
		Key:   "hammer_ball_peen",
		Label: "Marteau rivoir",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M14 5h5v4h-5zM14 7h-3a2 2 0 110-4h3v4zM14 9l-8 11a1.5 1.5 0 01-2.2-2L11.5 9" />`,
	},
	{
		Key:   "person_cycling",
		Label: "Cycliste",
		Paths: `<circle cx="15" cy="4.5" r="1.5" /><circle cx="5.5" cy="17.5" r="3" /><circle cx="18.5" cy="17.5" r="3" /><path stroke-linecap="round" stroke-linejoin="round" d="M12 17.5v-4l-3-2.5 3.5-3 2 2.5H18" />`,
	},
	{
		Key:   "keyboard_music",
		Label: "Clavier musical",
		Paths: `<rect x="2" y="4" width="20" height="16" rx="2" /><path stroke-linecap="round" stroke-linejoin="round" d="M6 8h4M14 8h.01M18 8h.01M2 12h20M6 12v4M10 12v4M14 12v4M18 12v4" />`,
	},
	{
		Key:   "clef_treble",
		Label: "Clé de sol",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M12 21c-1.8 0-3-1-3-2.5 0-1.2 1-2 2-2M12 21V4.5c0-1.5 1.5-2.5 2.5-1.5s.5 3.5-2.5 5.5c-3 2-5 4-5 6.5a4.5 4.5 0 004.5 4.5c2.5 0 4.5-1.8 4.5-4a3.5 3.5 0 00-3.5-3.5c-1.5 0-2.5 1-2.5 2.2" />`,
	},
	{
		Key:   "clef_bass",
		Label: "Clé de fa",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M6 9a4 4 0 018 0c0 4.5-4 8-8 10" /><circle cx="6.5" cy="9" r="1" /><circle cx="17.5" cy="7.5" r="1" /><circle cx="17.5" cy="12.5" r="1" />`,
	},
	{
		Key:   "motorbike",
		Label: "Moto (Lucide)",
		Paths: `<circle cx="5" cy="16" r="3" /><circle cx="19" cy="16" r="3" /><path stroke-linecap="round" stroke-linejoin="round" d="M8 16h5l3-6h-5l-3 6zM14 6h3l2 10M6 11h4" />`,
	},
	{
		Key:   "engine",
		Label: "Moteur / Mécanique",
		Paths: `<path stroke-linecap="round" stroke-linejoin="round" d="M7 8h8l2 2h3v6h-3l-2 2H8l-2-2H4v-5l3-3zM9 5h5M11.5 5v3M2 10v6M22 11v4" />`,
	},
}

var domainIconMap = func() map[string]DomainIconOption {
	m := make(map[string]DomainIconOption, len(domainIconCatalog))
	for _, opt := range domainIconCatalog {
		m[opt.Key] = opt
	}
	return m
}()

// DomainIcons retourne la liste ordonnée des icônes thématiques disponibles.
func DomainIcons() []DomainIconOption {
	return domainIconCatalog
}

// RenderDomainIcon rend l'icône SVG monochrome correspondant à la clé donnée (avec fallback texte pour les anciens emojis).
func RenderDomainIcon(icon, sizeClass string) template.HTML {
	key := strings.TrimSpace(icon)
	if key == "" {
		return ""
	}
	if sizeClass == "" {
		sizeClass = "h-5 w-5"
	}
	if opt, ok := domainIconMap[key]; ok {
		return template.HTML(fmt.Sprintf(
			`<svg class="%s shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2" aria-hidden="true">%s</svg>`,
			html.EscapeString(sizeClass),
			opt.Paths,
		))
	}
	// Fallback gracieux pour les anciens emojis déjà enregistrés
	return template.HTML(fmt.Sprintf(`<span class="leading-none">%s</span>`, html.EscapeString(key)))
}
