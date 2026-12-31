// Ce que l'écran des scénarios écrit et range (E06 AD-32, AD-33). Rien n'est
// évalué ni calculé à la place du hub : phases, prochain et dernier viennent de lui.
import type { components } from '../api/schema';

type Contrat = components['schemas']['Scenario'];
type Ordre = components['schemas']['OrdreScenario'];
type Variante = { si: { presence?: string; mode?: string; ete?: string }; position?: number; consigne?: number };
/** Champs de la story 3.4 (PR 108), à retirer quand le contrat les porte. */
type Action = Contrat['actions'][number] & {
  position?: number; consigne?: number; variantes?: Variante[]; valeurRetenue?: number;
  sansRefermer?: boolean; sansRouvrir?: boolean;
};
export type Scenario = Omit<Contrat, 'actions' | 'si'> & {
  actions: Action[];
  rejeu?: string[];
  si?: NonNullable<Contrat['si']> & { mode?: string; ete?: string };
};
export type Phase = { valeur: string; debut: string };
export type ListeScenarios = { phases: Phase[]; scenarios: Scenario[] };
type Declencheur = Scenario['quand'][number];

/** Noms des équipements et des groupes, donnés par la lecture de la maison. */
export type Noms = ReadonlyMap<string, string>;

export const PHASES = ['petit_matin', 'reveil', 'journee', 'soiree', 'nuit'];

/** Phase en cours, puis la suivante de ce jour ; toutes si elle est inconnue. */
export function phasesProches(actuelle: string, cycle: Phase[]): string[] {
  const i = PHASES.indexOf(actuelle);
  if (i < 0) return PHASES;
  const suivantes = [...PHASES.slice(i + 1), ...PHASES.slice(0, i)];
  const suivante = suivantes.find((v) => cycle.some((p) => p.valeur === v));
  return suivante ? [actuelle, suivante] : [actuelle];
}

const DE_LA: Record<string, string> = {
  petit_matin: 'du Petit matin', reveil: 'du Réveil', journee: 'de la Journée', soiree: 'de la Soirée', nuit: 'de la Nuit',
};
const LA: Record<string, string> = {
  petit_matin: 'le Petit matin', reveil: 'le Réveil', journee: 'la Journée', soiree: 'la Soirée', nuit: 'la Nuit',
};
const JOUR = 24 * 3_600_000;

const DECLENCHEURS = new Set(['bouton', 'appui', 'phase', 'heure', 'presence', 'lever']);
const CONDITIONS = new Set(['presence', 'mode', 'ete', 'phases', 'avant']);
const VALEURS = ['marche', 'niveau', 'position', 'consigne', 'inverser', 'variantes'];
const ACTIONS = new Set([
  'equipementId', 'groupeId', 'seulementAllumees', 'sansRefermer', 'sansRouvrir', 'valeurRetenue', ...VALEURS,
]);

const liste = (mots: string[], lien: string) =>
  mots.length < 2 ? (mots[0] ?? '') : `${mots.slice(0, -1).join(', ')} ${lien} ${mots.at(-1)}`;
const majuscule = (t: string) => t.charAt(0).toUpperCase() + t.slice(1);

/** « 7 h 05 » à partir de « 07:05 ». */
const horloge = (hhmm: string) => `${Number(hhmm.slice(0, 2))} h ${hhmm.slice(3, 5)}`;
const deux = (n: number) => String(n).padStart(2, '0');
const hhmm = (d: Date) => `${deux(d.getHours())}:${deux(d.getMinutes())}`;
export const heureDe = (iso: string) => horloge(hhmm(new Date(iso)));

export function quandCourt(iso: string, maintenant: Date): string {
  const d = new Date(iso);
  const minuit = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const ecart = Math.round((minuit(d) - minuit(maintenant)) / JOUR);
  const jour = ({ '-1': 'hier', 0: 'aujourd’hui', 1: 'demain' } as Record<string, string>)[String(ecart)]
    ?? `le ${deux(d.getDate())}/${deux(d.getMonth() + 1)}`;
  return `${jour} à ${heureDe(iso)}`;
}

// --- Place (AD-32) -----------------------------------------------------------

const minutes = (t: string) => Number(t.slice(0, 2)) * 60 + Number(t.slice(3, 5));

export interface Place {
  /** Colonne ; absente : « Quand quelque chose change ». */
  phase?: string;
  heure?: string;
  /** Minutes depuis le début du cycle, pour l'ordre dans la colonne. */
  rang: number;
}

const horaire = (d: Declencheur) => !!(d.phase || d.heure || d.lever);

export function placeDe(s: Scenario, phases: Phase[]): Place {
  const d = s.quand.find(horaire);
  if (!d || !phases.length) return { rang: 0 };
  const origine = minutes(hhmm(new Date(phases[0].debut)));
  const depuis = (t: string) => (minutes(t) - origine + 1440) % 1440;
  let t = d.heure;
  if (d.phase) {
    const p = phases.find((x) => x.valeur === d.phase);
    t = p && hhmm(new Date(p.debut));
  } else if (d.lever) {
    const instant = [s.prochaine, s.derniere].find((x) => x?.declencheur === 'lever')?.prevueLe;
    t = instant && hhmm(new Date(instant));
  }
  if (!t) return { rang: 0 };
  const rang = depuis(t);
  // Dernière phase commencée à cette heure du cycle.
  const phase = d.phase ?? phases.findLast((p) => depuis(hhmm(new Date(p.debut))) <= rang)?.valeur;
  return { phase, heure: horloge(t), rang };
}

// --- État (AD-33) ------------------------------------------------------------

export interface Etat {
  genre: 'desactive' | 'prevu' | 'fait' | 'ecarte' | 'echec' | 'aucun';
  texte: string;
}

function dansLeCycle(x: { declencheur: string; prevueLe: string }, phases: Phase[]): boolean {
  if (!phases.length) return false;
  const instant = Date.parse(x.prevueLe);
  if (x.declencheur.startsWith('phase:')) {
    const p = phases.find((q) => q.valeur === x.declencheur.slice(6));
    return !!p && Date.parse(p.debut) === instant;
  }
  const debut = Date.parse(phases[0].debut);
  return instant >= debut && instant < debut + JOUR;
}

const MOTIFS: Record<string, string> = {
  'refus conditions_non_remplies': 'Pas lancé : conditions non remplies',
  'refus thermostat_arrete': 'Pas envoyé : chauffage arrêté',
  'echec membres_en_echec': 'Un équipement au moins n’a pas suivi',
  'echec manque': 'Manqué : hub arrêté ou en retard',
  'echec journal_indisponible': 'Rien envoyé : journal du hub indisponible',
  'echec annulee': 'Interrompu par l’arrêt du hub',
};

function resultat(d: NonNullable<Scenario['derniere']>): Etat {
  if (d.resultat === 'succes') return { genre: 'fait', texte: 'Fait' };
  const texte = MOTIFS[`${d.resultat} ${d.motif}`] ?? 'Pas abouti';
  return { genre: d.resultat === 'refus' ? 'ecarte' : 'echec', texte };
}

const minuscule = (t: string) => t.charAt(0).toLowerCase() + t.slice(1);

/** « Aujourd’hui à 8 h 05, fait ». */
export const dernier = (d: NonNullable<Scenario['derniere']>, maintenant: Date) =>
  `${majuscule(quandCourt(d.prevueLe, maintenant))}, ${minuscule(resultat(d).texte)}`;

export function etatDe(s: Scenario, phases: Phase[], maintenant: Date): Etat {
  if (s.etat === 'inactif') return { genre: 'desactive', texte: 'Désactivé' };
  if (s.prochaine && dansLeCycle(s.prochaine, phases)) return { genre: 'prevu', texte: 'Prévu' };
  const d = s.derniere;
  if (d && dansLeCycle(d, phases)) return resultat(d);
  if (s.prochaine) return { genre: 'prevu', texte: `Prochain : ${quandCourt(s.prochaine.prevueLe, maintenant)}` };
  if (!d) return { genre: 'aucun', texte: 'Pas encore lancé' };
  const r = resultat(d);
  return { genre: r.genre, texte: `Dernière fois ${minuscule(dernier(d, maintenant))}` };
}

/** « dans 6 h 38 » pour un scénario prévu, « il y a 3 h 10 » pour un passé ; vide sinon. */
export function delai(s: Scenario, etat: Etat, maintenant: Date): string {
  if (etat.genre === 'desactive' || etat.genre === 'aucun') return '';
  const aVenir = etat.genre === 'prevu';
  const instant = aVenir ? s.prochaine?.prevueLe : s.derniere?.heure ?? s.derniere?.prevueLe;
  if (!instant) return '';
  const ecart = Date.parse(instant) - maintenant.getTime();
  const min = Math.floor((aVenir ? ecart : -ecart) / 60_000);
  if (min < 1) return aVenir ? 'dans moins d’une minute' : 'à l’instant';
  let duree = `${min} min`;
  if (min >= 1440) duree = `${Math.floor(min / 1440)} j`;
  else if (min >= 60) duree = `${Math.floor(min / 60)} h ${String(min % 60).padStart(2, '0')}`;
  return aVenir ? `dans ${duree}` : `il y a ${duree}`;
}

// --- Textes ------------------------------------------------------------------

const inconnu = (objet: object, connus: Set<string>) => Object.keys(objet).some((k) => !connus.has(k));

function declencheur(d: Declencheur, noms: Noms): string {
  if (!inconnu(d, DECLENCHEURS)) {
    if (d.phase && DE_LA[d.phase]) return `au début ${DE_LA[d.phase]}`;
    if (d.heure) return `à ${horloge(d.heure)}`;
    if (d.presence === 'presents') return 'au retour';
    if (d.presence === 'absents') return 'au départ';
    if (d.bouton) return `à l’appui ${d.appui ?? ''} sur ${noms.get(d.bouton) ?? 'un bouton'}`;
    if (d.lever) {
      const { hiver, ete } = d.lever;
      const sens = hiver < 0 ? 'avant' : 'après';
      const duree = hiver === ete ? `${Math.abs(hiver)}` : `${Math.abs(hiver)} à ${Math.abs(ete)}`;
      return `${duree} min ${sens} le lever du soleil`;
    }
  }
  return 'déclencheur non reconnu';
}

export const CAUSES = (v: { presence?: string; mode?: string; ete?: string }) => [
  v.mode === 'vacances' && 'en Vacances',
  v.mode === 'normal' && 'hors Vacances',
  v.ete === 'actif' && 'avec l’Été',
  v.ete === 'inactif' && 'sans l’Été',
  v.presence === 'absents' && 'maison vide',
  v.presence === 'presents' && 'quelqu’un à la maison',
].filter(Boolean) as string[];

export function quand(s: Scenario, noms: Noms): string {
  const phrase = majuscule(s.quand.map((d) => declencheur(d, noms)).join(', ou '));
  if (!s.rejeu?.length) return phrase;
  const phases = liste(s.rejeu.map((p) => LA[p] ?? p), 'ou');
  return `${phrase}. Ensuite, pendant ${phases}, si la présence, le mode ou l’Été change`;
}

export function conditions(s: Scenario): string {
  const si = s.si;
  if (!si) return '';
  const textes = CAUSES(si);
  // Une clé ou une valeur inconnue ne doit pas faire croire à un scénario sans condition.
  const attendues = [si.presence, si.mode, si.ete].filter(Boolean).length;
  if (inconnu(si, CONDITIONS) || textes.length !== attendues) return 'Condition non reconnue';
  if (si.phases?.length) textes.push(`pendant ${liste(si.phases.map((p) => LA[p] ?? p), 'ou')}`);
  if (si.avant) textes.push(`avant ${horloge(si.avant)}`);
  return majuscule(textes.join(', '));
}

/** Les autres déclencheurs, écrits sur la carte : le scénario n'est pas répété. */
export function autres(s: Scenario, noms: Noms): string {
  const premier = s.quand.find(horaire) ?? s.quand[0];
  const reste = s.quand.filter((d) => d !== premier);
  if (!reste.length) return '';
  const avant = s.si?.avant ? `, avant ${horloge(s.si.avant)}` : '';
  return `Aussi ${reste.map((d) => declencheur(d, noms)).join(', ')}${avant}`;
}

/** Titre d'une carte sans heure ; vide pour un scénario à heure, les horaires étant suspendus. */
export const titreSansHeure = (s: Scenario, noms: Noms) =>
  s.quand.some(horaire) ? '' : majuscule(declencheur(s.quand[0] ?? {}, noms));

const valeurDe = (a: Action, v: { position?: number; consigne?: number }) =>
  a.consigne !== undefined || v.consigne !== undefined ? `à ${(v.consigne ?? a.consigne)?.toLocaleString('fr-FR')} °C` : `à ${v.position ?? a.position} %`;

function cible(a: Action, noms: Noms): string {
  return noms.get(a.equipementId ?? a.groupeId ?? '') ?? 'Équipement inconnu';
}

function reconnue(a: Action): boolean {
  const variantes = (a.variantes ?? []).every((v) => CAUSES(v.si).length === Object.keys(v.si).length);
  return !inconnu(a, ACTIONS) && VALEURS.some((k) => k in a) && variantes;
}

const dependDe = (variantes: Variante[]) =>
  liste([...new Set(variantes.flatMap((v) => Object.keys(v.si)))]
    .map((k) => ({ presence: 'la présence', mode: 'le mode', ete: 'l’Été' })[k] ?? k), 'et');

/** Une action sur la carte. « passe » : la valeur envoyée n'est plus connue. */
export function actionCourte(a: Action, noms: Noms, passe: boolean): string {
  if (!reconnue(a)) return 'Action non reconnue';
  const nom = cible(a, noms);
  if (a.variantes?.length) {
    if (!passe && a.valeurRetenue !== undefined) {
      const retenue = a.consigne === undefined ? { position: a.valeurRetenue } : { consigne: a.valeurRetenue };
      return `${nom} ${valeurDe(a, retenue)}`;
    }
    return `${nom}, selon ${dependDe(a.variantes)}`;
  }
  if (a.position !== undefined || a.consigne !== undefined) return `${nom} ${valeurDe(a, {})}`;
  if (a.niveau !== undefined) return `${nom} à ${a.niveau} %`;
  if (a.inverser) return `${nom} : bascule`;
  if (a.seulementAllumees && a.marche === false) return 'Lumières encore allumées éteintes';
  const pluriel = a.groupeId ? 's' : '';
  return `${nom} ${a.marche ? 'allumée' : 'éteinte'}${pluriel}`;
}

/** Une ligne d'une carte : un ordre, un équipement qui n'a pas suivi, ou une phrase. */
export type LigneCarte = { genre: 'ordre' | 'echec' | 'note'; texte: string };
type Moment = { presence?: string; mode?: string; ete?: string };

const AUCUNE: LigneCarte[] = [{ genre: 'note', texte: 'Aucune action' }];
// Issues pour lesquelles rien n'a été envoyé, même sans les ordres enregistrés.
const SANS_ORDRE = new Set(['conditions_non_remplies', 'manque']);
const CONTRAIRES: Record<string, Record<string, string>> = {
  presence: { presents: 'la maison est vide', absents: 'quelqu’un est à la maison' },
  mode: { normal: 'mode Vacances', vacances: 'hors Vacances' },
  ete: { actif: 'l’Été est inactif', inactif: 'l’Été est actif' },
};

/** Pourquoi rien ne partira : les conditions que le moment ne remplit pas. */
function causes(si: Scenario['si'], moment: Moment): string {
  const textes = (['presence', 'mode', 'ete'] as const).flatMap((k) => {
    const voulu = si?.[k];
    return voulu && voulu !== moment[k] ? [CONTRAIRES[k][voulu] ?? 'conditions non remplies'] : [];
  });
  return textes.join(', ') || 'conditions non remplies';
}

function lignesOrdres(ordres: Ordre[], noms: Noms): LigneCarte[] {
  if (!ordres.length) return AUCUNE;
  return ordres.flatMap((o) => {
    const action = { equipementId: o.equipementId, groupeId: o.groupeId, [o.capacite]: o.valeur } as Action;
    const rates: LigneCarte[] = (o.echecs ?? []).map((id) => ({ genre: 'echec', texte: `${noms.get(id) ?? 'Équipement inconnu'} n’a pas suivi` }));
    return [{ genre: 'ordre', texte: actionCourte(action, noms, false) } as LigneCarte, ...rates];
  });
}

/**
 * Les actions d'une carte : envoyées pour un déclenchement passé, prévues pour
 * le prochain (E03 AD-53). La règle reste quand le hub ne sait pas les donner.
 */
export function lignesCarte(s: Scenario, etat: Etat, noms: Noms, moment: Moment): LigneCarte[] {
  if (etat.genre === 'desactive') return AUCUNE;
  const passe = etat.genre !== 'prevu';
  const regle = s.actions.map((a): LigneCarte => ({ genre: 'ordre', texte: actionCourte(a, noms, passe && etat.genre !== 'aucun') }));
  if (etat.genre === 'aucun') return regle;
  if (!passe) {
    const p = s.prochaine;
    if (p?.motif) return [{ genre: 'note', texte: `Rien ne partira : ${causes(s.si, moment)}` }];
    return p?.actions ? lignesOrdres(p.actions, noms) : regle;
  }
  const d = s.derniere;
  if (d?.motif && SANS_ORDRE.has(d.motif)) return AUCUNE;
  return d?.actions ? lignesOrdres(d.actions, noms) : regle;
}

/** Une action dans le détail : la valeur du moment, puis les autres. */
export function actionDetail(a: Action, noms: Noms): string[] {
  if (!reconnue(a) || !a.variantes?.length) return [actionCourte(a, noms, false)];
  const lignes = a.valeurRetenue === undefined ? [cible(a, noms)] : [`${actionCourte(a, noms, false)}, en ce moment`];
  for (const v of a.variantes) lignes.push(`${valeurDe(a, v).slice(2)} ${CAUSES(v.si).join(', ')}`);
  lignes.push(`Sinon ${valeurDe(a, {}).slice(2)}`);
  return lignes;
}

/** « Prochain : Extinction du soir, à 23 h 00 ». */
export function prochain(scenarios: Scenario[], maintenant: Date): string {
  const s = scenarios
    .filter((x) => x.etat === 'actif' && x.prochaine)
    .sort((a, b) => Date.parse(a.prochaine!.prevueLe) - Date.parse(b.prochaine!.prevueLe))[0];
  if (!s) return '';
  const q = quandCourt(s.prochaine!.prevueLe, maintenant).replace('aujourd’hui ', '');
  return `Prochain : ${s.nom}, ${q}`;
}
