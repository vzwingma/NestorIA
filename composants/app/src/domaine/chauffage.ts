// Le cadran, ses textes et les mesures des pièces (E06 AD-51 à AD-57).
import type { Scenario } from './scenarios';
import type { Equipement, LimitesConsigne, Maison, Piece } from './types';

const nombre = (n: number) => n.toLocaleString('fr-FR');
export const degres = (n: number) => `${nombre(n)}°`;

/** L'arc fait 270°, ouvert en bas ; angles en degrés, sens des aiguilles depuis l'est. */
export const DEBUT = 135;
export const COURSE = 270;

export const borner = (v: number, l: LimitesConsigne) =>
  Math.min(l.max, Math.max(l.min, l.min + Math.round((v - l.min) / l.pas) * l.pas));

export const placeSurArc = (v: number, l: LimitesConsigne) => (borner(v, l) - l.min) / (l.max - l.min);

export function pointSurArc(place: number, rayon: number, centre: number) {
  const a = ((DEBUT + COURSE * place) * Math.PI) / 180;
  return { x: centre + rayon * Math.cos(a), y: centre + rayon * Math.sin(a) };
}

/** Valeur visée par le doigt, à (dx, dy) du centre ; dans le creux, le bout le plus proche. */
export function valeurAuDoigt(dx: number, dy: number, l: LimitesConsigne): number {
  let a = ((Math.atan2(dy, dx) * 180) / Math.PI - DEBUT + 720) % 360;
  if (a > COURSE) a = a > COURSE + (360 - COURSE) / 2 ? 0 : COURSE;
  return borner(l.min + (a / COURSE) * (l.max - l.min), l);
}

export type Cadran = { titre: 'À envoyer' | 'Demandée' | 'Consigne'; valeur?: number; phrase: string };

/**
 * Ce que le cadran montre (AD-53). « choisie » : pas encore partie ou en cours
 * d'envoi ; « echec » : demande disparue sans confirmation.
 */
export function cadran(e: Equipement, choisie: number | null, echec: number | null): Cadran {
  const { consigne } = e.etat;
  const demande = e.demande?.valeur;
  if (choisie !== null) return { titre: 'À envoyer', valeur: choisie, phrase: '' };
  if (demande !== undefined) {
    const regle = consigne === undefined ? '' : `, réglé sur ${degres(consigne)}`;
    return { titre: 'Demandée', valeur: demande, phrase: `En attente du thermostat${regle}. Cela peut prendre quelques minutes.` };
  }
  let phrase = consigne === undefined ? 'Consigne inconnue' : 'Consigne confirmée par le thermostat';
  if (echec !== null && consigne !== undefined && echec !== consigne) {
    phrase = `Le thermostat n'a pas confirmé ${degres(echec)}. Il reste réglé sur ${degres(consigne)}.`;
  }
  return { titre: 'Consigne', valeur: consigne, phrase };
}

export type Suivie = { valeur: number; depuis: string } | null;

/** Le hub efface une demande au bout de 5 min ; au-delà, on ne conclut plus. */
const OUBLI = 6 * 60_000;

/** Valeur restée sans confirmation quand la demande suivie disparaît (AD-53). */
export function sansSuite(suivie: Suivie, e: Equipement, maintenant = Date.now()): number | null {
  if (!suivie || e.demande || suivie.valeur === e.etat.consigne) return null;
  return maintenant - Date.parse(suivie.depuis) > OUBLI ? null : suivie.valeur;
}

/** Tuile « Chauffage » de la pièce (AD-51). */
export function etatChauffage(e: Equipement): string {
  if (e.disponibilite === 'injoignable') return 'Injoignable';
  if (e.etat.regime === 'arret') return 'Arrêté';
  const { consigne } = e.etat;
  if (consigne === undefined) return 'Inconnu';
  if (e.demande) return `${degres(consigne)}, ${degres(e.demande.valeur)} demandés`;
  return degres(consigne);
}

/** Le plus proche réglage automatique du thermostat (AD-55). */
export function prochainReglage(scenarios: Scenario[], id: string): { heure: string; valeur: number } | null {
  let proche: { heure: string; valeur: number } | null = null;
  for (const s of scenarios) {
    const heure = s.prochaine?.prevueLe;
    const valeur = s.actions.find((a) => a.equipementId === id && a.valeurRetenue !== undefined)?.valeurRetenue;
    if (s.etat !== 'actif' || !heure || valeur === undefined) continue;
    if (!proche || Date.parse(heure) < Date.parse(proche.heure)) proche = { heure, valeur };
  }
  return proche;
}

const hhmm = (d: Date) => d.toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' });

export function phraseReglage(r: { heure: string; valeur: number }, maintenant = new Date()): string {
  const d = new Date(r.heure);
  const demain = new Date(maintenant);
  demain.setDate(demain.getDate() + 1);
  let jour = 'après-demain ';
  if (d.toDateString() === maintenant.toDateString()) jour = '';
  else if (d.toDateString() === demain.toDateString()) jour = 'demain ';
  return `Réglage automatique ${jour}à ${hhmm(d)} : ${degres(r.valeur)}`;
}

/** Délai de l'alerte « muet » (config/supervision.yaml), pour un invité, qui ne reçoit pas les alertes. */
const SILENCE_MS = 24 * 3_600_000;

type Relevee = Pick<Maison, 'equipements' | 'alertes'>;

/** Mesure à ne pas croire : capteur injoignable ou muet, même si la passerelle le dit joignable (AD-57). */
export function mesureDouteuse(equipementId: string, { equipements, alertes }: Relevee, maintenant = Date.now()): boolean {
  const e = equipements.find((x) => x.id === equipementId);
  return (
    e?.disponibilite === 'injoignable' ||
    alertes.some((a) => a.etat === 'ouverte' && a.cible?.id === equipementId && (a.type === 'equipement_muet' || a.type === 'equipement_injoignable')) ||
    (!!e?.misAJour && maintenant - Date.parse(e.misAJour) > SILENCE_MS)
  );
}

export type Releve = { piece: Piece; temperature?: string; humidite?: string; douteuse: boolean };

/** Mesures d'une pièce à capteur climat, lues dans `mesure` (AD-57). */
export function releve(piece: Piece, maison: Relevee, maintenant = Date.now()): Releve | null {
  const m = piece.mesure;
  if (!m) return null;
  const r: Releve = { piece, douteuse: false };
  if (typeof m.temperature === 'number') r.temperature = degres(m.temperature);
  if (typeof m.humidite === 'number') r.humidite = `Humidité ${nombre(Math.round(m.humidite))} %`;
  // Sans aucune valeur, il n'y a rien à mettre en doute.
  r.douteuse = !!(r.temperature ?? r.humidite) && mesureDouteuse(m.equipementId, maison, maintenant);
  return r;
}

/** Une mesure lue par un lecteur d'écran. */
export const lire = (r: Releve) =>
  [r.temperature ?? 'Inconnu', r.humidite, r.douteuse && 'mesure peu fiable'].filter(Boolean).join(', ');
