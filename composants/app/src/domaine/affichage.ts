// Ce que l'écran écrit (E06-REQ-01, 08, 10 ; EXPERIENCE.md).
import { mesureDouteuse } from './chauffage.ts';
import type { Alerte, Equipement, Groupe, Maison, Piece, Statut } from './types';

export const pluriel = (n: number, mot: string) => `${n} ${mot}${n > 1 ? 's' : ''}`;

export const nombre = (n: number) => n.toLocaleString('fr-FR');

export function resumeVolets(volets: Equipement[]): { texte: string; court: string } {
  const ouverts = volets.filter((v) => v.etat.ouvert).length;
  if (ouverts === 0) return { texte: 'Volets fermés', court: 'Fermés' };
  if (ouverts === volets.length) return { texte: 'Volets ouverts', court: 'Ouverts' };
  const court = `${ouverts} ${ouverts > 1 ? 'ouverts' : 'ouvert'}`;
  return { texte: `${pluriel(ouverts, 'volet')} ${ouverts > 1 ? 'ouverts' : 'ouvert'}`, court };
}

export const estLumiere = (e: Equipement) => e.type === 'lumiere' || e.type === 'lumiere_switch';
export const aUneTuile = (e: Equipement) => estLumiere(e) || e.type === 'prise' || e.type === 'volet';

export function etatEquipement(e: Equipement, coupee: boolean): string {
  if (coupee) return 'Coupée au mur';
  if (e.disponibilite === 'injoignable') return 'Injoignable';
  if (e.type === 'volet') {
    // La position reçue en cours de route arrive trop tard pour être juste.
    if (e.mouvement) return `Vers ${e.mouvement.cible} %`;
    const p = e.etat.position;
    if (p === undefined) return 'Inconnu';
    if (p === 0) return 'Fermé';
    return p === 100 ? 'Ouvert' : `Ouvert à ${p} %`;
  }
  if (e.etat.marche === undefined) return 'Inconnu';
  if (!e.etat.marche) return 'Éteinte';
  return e.etat.niveau !== undefined && e.capacites.includes('niveau') ? `Allumée, ${e.etat.niveau} %` : 'Allumée';
}

export const estVolets = (g: Groupe) => g.famille === 'volets';

/** Les membres que le groupe peut commander maintenant. */
export const joignables = (g: Groupe, equipements: Equipement[]) =>
  equipements.filter((e) => g.equipementIds.includes(e.id) && !g.indisponibles.includes(e.id));

/** Des volets à 1 % près sont à la même position : leurs moteurs ne s'arrêtent pas tous au même cran. */
const ECART_TOLERE = 1;
const memePosition = (p: Groupe['etat']['position']) => !!p?.mixte && p.max! - p.min! <= ECART_TOLERE;

/** Lumières : l'une allumée, l'autre éteinte. Volets : pas tous à la même position, à 1 % près. */
export const estMixte = (g: Groupe) => {
  if (!estVolets(g)) return !!g.etat.marche?.mixte;
  return !memePosition(g.etat.position) && !!(g.etat.ouvert?.mixte || g.etat.position?.mixte);
};

export function etatGroupe(g: Groupe, equipements: Equipement[]): string {
  const membres = joignables(g, equipements);
  if (estVolets(g)) {
    if (!g.etat.ouvert) return 'Inconnu';
    if (estMixte(g) && g.etat.ouvert.mixte) {
      const n = membres.filter((e) => e.etat.ouvert).length;
      return `Mixte : ${n} ${n > 1 ? 'ouverts' : 'ouvert'} sur ${membres.length}`;
    }
    const p = g.etat.position;
    if (estMixte(g) && p?.mixte) return `Mixte : de ${p.min} à ${p.max} %`;
    return g.etat.ouvert.valeur ? 'Ouverts' : 'Fermés';
  }
  if (!g.etat.marche) return 'Inconnu';
  if (g.etat.marche.mixte) {
    const n = membres.filter((e) => e.etat.marche).length;
    return `Mixte : ${n} ${n > 1 ? 'allumées' : 'allumée'} sur ${membres.length}`;
  }
  return g.etat.marche.valeur ? 'Allumées' : 'Éteintes';
}

/** Tous les volets de la maison : une tuile, et le raccourci « Fermer les volets ». */
export const TOUS_VOLETS = 'tous-volets';

/** Groupes de la pièce (au moins un membre ici), puis les autres. « Toutes
 *  lumières » n'a que son raccourci ; « Tous les volets » n'est d'aucune pièce. */
export function groupesDe(groupes: Groupe[], equipements: Equipement[], pieceId: string): { ici: Groupe[]; autres: Groupe[] } {
  const ici: Groupe[] = [];
  const autres: Groupe[] = [];
  for (const g of groupes) {
    if (g.alias === 'toutes-lumieres') continue;
    const present = g.alias !== TOUS_VOLETS && g.equipementIds.some((id) => equipements.find((e) => e.id === id)?.pieceId === pieceId);
    (present ? ici : autres).push(g);
  }
  return { ici, autres };
}

export type Fait = { genre: 'temperature' | 'lumieres' | 'volets'; texte: string; court: string; douteuse?: boolean };

/** Ce qu'une case du plan montre : température, lumières allumées, volets. Les pannes restent aux Alertes. */
export function resumePiece(piece: Piece, maison: Pick<Maison, 'equipements' | 'alertes'>): Fait[] {
  const { equipements } = maison;
  const ici = equipements.filter((e) => e.pieceId === piece.id);
  const faits: Fait[] = [];
  if (piece.mesure?.temperature !== undefined) {
    const t = `${nombre(piece.mesure.temperature)}°`;
    const douteuse = mesureDouteuse(piece.mesure.equipementId, maison);
    faits.push({ genre: 'temperature', texte: douteuse ? `${t}, mesure peu fiable` : t, court: t, douteuse });
  }
  const allumees = ici.filter((e) => estLumiere(e) && e.etat.marche && e.disponibilite !== 'injoignable').length;
  if (allumees) {
    const t = `${allumees} allumée${allumees > 1 ? 's' : ''}`;
    faits.push({ genre: 'lumieres', texte: t, court: t });
  }
  const volets = ici.filter((e) => e.type === 'volet');
  if (volets.length) faits.push({ genre: 'volets', ...resumeVolets(volets) });
  return faits;
}

export const statut = (statuts: Statut[], cle: Statut['cle']) => statuts.find((s) => s.cle === cle);

const PHASES: Record<string, string> = {
  petit_matin: 'Petit matin',
  reveil: 'Réveil',
  journee: 'Journée',
  soiree: 'Soirée',
  nuit: 'Nuit',
};
export const nomPhase = (v: unknown) => PHASES[String(v)] ?? 'Phase inconnue';

export type Filtre = 'erreurs' | 'alertes' | 'terminees';

/** Filtre d'une alerte : une gravité absente ou inconnue compte comme erreur (E06 AD-12). */
function filtreDe(a: Alerte): Filtre {
  if (a.etat === 'resolue') return 'terminees';
  return a.gravite === 'alerte' ? 'alertes' : 'erreurs';
}

/** Alertes des filtres cochés : erreurs, puis alertes, puis terminées. */
export function filtrer(alertes: Alerte[], filtres: readonly Filtre[]): Alerte[] {
  const ordre: Filtre[] = ['erreurs', 'alertes', 'terminees'];
  return ordre.filter((f) => filtres.includes(f)).flatMap((f) => alertes.filter((a) => filtreDe(a) === f));
}

/** Sous une ouverture oubliée : le bouton « Laisser ouvert », ou pourquoi il n'y est plus (E06 AD-56). */
export function suiteRappels(a: Alerte): { bouton: true } | { texte: string } | null {
  if (a.type !== 'ouverture_oubliee' || a.etat !== 'ouverte' || !a.rappels) return null;
  if (a.rappels.arretesLe) return { texte: "Rappels arrêtés jusqu'à la fermeture" };
  return a.rappels.prochainLe ? { bouton: true } : { texte: 'Dernier rappel envoyé' };
}

/** « Hub 0.1.0 du 23/12/2026 », avec « (a0f63a65) » si demandé ; une version d'une autre forme telle quelle. */
export function versionLisible(v: string, commit = false): string {
  const m = /^(\d+\.\d+\.\d+(?:-dev)?)-(\d{4})(\d{2})(\d{2})-(.+)$/.exec(v);
  if (!m) return `Hub ${v}`;
  const [, version, annee, mois, jour, sha] = m;
  const suffixe = commit ? ' (' + sha + ')' : '';
  return `Hub ${version} du ${jour}/${mois}/${annee}${suffixe}`;
}

export const heure = (iso: string) =>
  new Date(iso).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' });
export const jourEtHeure = (iso: string) =>
  `${new Date(iso).toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit' })} à ${heure(iso)}`;
/** « Mise à jour… État de 08:32 » ; le jour est dit si ce n'est pas aujourd'hui. */
export const phraseMiseAJour = (luLe: string, maintenant = new Date()) => {
  const aujourdhui = new Date(luLe).toDateString() === maintenant.toDateString();
  return aujourdhui ? `Mise à jour… État de ${heure(luLe)}` : `Mise à jour… État du ${jourEtHeure(luLe)}`;
};

/** Plus petit côté de l'écran sous 600 px : un téléphone (E06 AD-21). */
export const petitEcran = ({ width, height }: { width: number; height: number }) => Math.min(width, height) < 600;
