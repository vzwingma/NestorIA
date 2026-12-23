package phases

// Coucher du soleil et durée du jour par les formules du calculateur solaire
// de la NOAA (E03 AD-4), sans dépendance ni accès à internet.

import (
	"math"
	"time"
)

// zenithCoucher : centre du soleil à 90,833° (réfraction et rayon du disque).
const zenithCoucher = 90.833

func rad(d float64) float64 { return d * math.Pi / 180 }
func deg(r float64) float64 { return r * 180 / math.Pi }

// soleil donne, à un instant, la déclinaison (radians) et l'équation du temps
// (minutes).
func soleil(t time.Time) (declinaison, equation float64) {
	jj := float64(t.Unix())/86400 + 2440587.5
	s := (jj - 2451545) / 36525 // siècles depuis J2000
	longMoyenne := rad(math.Mod(280.46646+s*(36000.76983+s*0.0003032), 360))
	anomalie := rad(357.52911 + s*(35999.05029-0.0001537*s))
	excentricite := 0.016708634 - s*(0.000042037+0.0000001267*s)
	centre := math.Sin(anomalie)*(1.914602-s*(0.004817+0.000014*s)) +
		math.Sin(2*anomalie)*(0.019993-0.000101*s) + math.Sin(3*anomalie)*0.000289
	noeud := rad(125.04 - 1934.136*s)
	longApparente := longMoyenne + rad(centre-0.00569-0.00478*math.Sin(noeud))
	obliquiteMoyenne := 23 + (26+(21.448-s*(46.815+s*(0.00059-s*0.001813)))/60)/60
	obliquite := rad(obliquiteMoyenne + 0.00256*math.Cos(noeud))
	declinaison = math.Asin(math.Sin(obliquite) * math.Sin(longApparente))
	y := math.Pow(math.Tan(obliquite/2), 2)
	equation = 4 * deg(y*math.Sin(2*longMoyenne)-2*excentricite*math.Sin(anomalie)+
		4*excentricite*y*math.Sin(anomalie)*math.Cos(2*longMoyenne)-
		0.5*y*y*math.Sin(4*longMoyenne)-1.25*excentricite*excentricite*math.Sin(2*anomalie))
	return declinaison, equation
}

// demiJour : angle horaire du coucher, en degrés.
func demiJour(latitude, declinaison float64) float64 {
	l := rad(latitude)
	c := math.Cos(rad(zenithCoucher))/(math.Cos(l)*math.Cos(declinaison)) - math.Tan(l)*math.Tan(declinaison)
	return deg(math.Acos(max(-1, min(1, c))))
}

// coucher renvoie l'instant du coucher du soleil, en métropole, à la date
// donnée.
func coucher(p Position, annee int, mois time.Month, jour int) time.Time {
	minuit := time.Date(annee, mois, jour, 0, 0, 0, 0, time.UTC)
	t := minuit.Add(18 * time.Hour)
	// Deux passes : la position du soleil est reprise à l'heure du coucher.
	for range 2 {
		declinaison, equation := soleil(t)
		minutes := 720 - 4*p.Longitude - equation + 4*demiJour(p.Latitude, declinaison)
		t = minuit.Add(time.Duration(minutes * float64(time.Minute)))
	}
	return t
}

// leverSoleil renvoie l'instant du lever du soleil, en métropole, à la date
// donnée.
func leverSoleil(p Position, annee int, mois time.Month, jour int) time.Time {
	minuit := time.Date(annee, mois, jour, 0, 0, 0, 0, time.UTC)
	t := minuit.Add(6 * time.Hour)
	// Deux passes : la position du soleil est reprise à l'heure du lever.
	for range 2 {
		declinaison, equation := soleil(t)
		minutes := 720 - 4*p.Longitude - equation - 4*demiJour(p.Latitude, declinaison)
		t = minuit.Add(time.Duration(minutes * float64(time.Minute)))
	}
	return t
}

// dureeDuJour en minutes.
func dureeDuJour(p Position, annee int, mois time.Month, jour int) float64 {
	declinaison, _ := soleil(time.Date(annee, mois, jour, 12, 0, 0, 0, time.UTC))
	return 8 * demiJour(p.Latitude, declinaison)
}

// partDeLEte situe la durée du jour entre le solstice d'hiver (0) et le
// solstice d'été (1) de l'année.
func partDeLEte(p Position, annee int, mois time.Month, jour int) float64 {
	court := dureeDuJour(p, annee, time.December, 21)
	long := dureeDuJour(p, annee, time.June, 21)
	return max(0, min(1, (dureeDuJour(p, annee, mois, jour)-court)/(long-court)))
}
