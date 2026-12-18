package main

import (
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Ping è scritto in italiano: T(testo) restituisce la traduzione nella lingua scelta.
// Il testo italiano fa da chiave, così il codice resta leggibile.

var curLang atomic.Value // "it" o "en"

// setLang applica la lingua delle impostazioni ("" = quella del sistema).
func setLang(pref string) {
	l := pref
	if l != "it" && l != "en" {
		l = SystemLang()
		if l != "it" {
			l = "en"
		}
	}
	curLang.Store(l)
}

func lang() string {
	l, _ := curLang.Load().(string)
	return l
}

func T(s string) string {
	if lang() == "en" {
		if v, ok := english[s]; ok {
			return v
		}
	}
	return s
}

// langFromEnv: lingua dalle variabili d'ambiente POSIX.
func langFromEnv() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		if v := os.Getenv(k); v != "" && v != "C" && v != "POSIX" {
			return strings.ToLower(v[:min(2, len(v))])
		}
	}
	return "en"
}

// ---- date ----

var (
	giorni       = []string{"dom", "lun", "mar", "mer", "gio", "ven", "sab"}
	giorniLunghi = []string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"}
	mesi         = []string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"}
	daysEn       = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	daysLongEn   = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	monthsEn     = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
)

func dayShort(i int) string {
	if lang() == "en" {
		return daysEn[i]
	}
	return giorni[i]
}

func dayLong(i int) string {
	if lang() == "en" {
		return daysLongEn[i]
	}
	s := giorniLunghi[i]
	return strings.ToUpper(s[:1]) + s[1:]
}

func monthName(i int) string {
	if lang() == "en" {
		return monthsEn[i]
	}
	return mesi[i]
}

// trStored traduce i testi che Ping salva nell'archivio insieme ai messaggi
// (es. "Messaggio vocale · 0:42"), che restano nella lingua in cui sono arrivati.
func trStored(s string) string {
	for _, k := range []string{"Messaggio vocale", "Chiamata vocale in arrivo", "Videochiamata in arrivo",
		"Voice message", "Incoming voice call", "Incoming video call"} {
		if rest, ok := strings.CutPrefix(s, k); ok {
			return T(itKey(k)) + rest
		}
	}
	return s
}

// itKey: la chiave italiana di un testo inglese salvato.
func itKey(s string) string {
	for k, v := range english {
		if v == s {
			return k
		}
	}
	return s
}

// fullDate: "18 settembre 2024" / "September 18, 2024".
func fullDate(t time.Time) string {
	m := monthName(int(t.Month() - 1))
	if lang() == "en" {
		return m + " " + strconv.Itoa(t.Day()) + ", " + strconv.Itoa(t.Year())
	}
	return strconv.Itoa(t.Day()) + " " + m + " " + strconv.Itoa(t.Year())
}
