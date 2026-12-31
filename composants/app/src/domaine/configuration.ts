// La configuration du hub lue pour être dessinée (E06 AD-99 à AD-101). Rien ne
// vient des commentaires YAML, et un réglage inconnu est signalé (AD-100).
import { parse } from 'yaml';
import { CAUSES } from './scenarios.ts';

// --- Formes attendues ----------------------------------------------------------

/** « a|b » : une valeur parmi celles que l'écran sait dessiner ; « * » : champ volontairement absent du dessin. */
type Forme = string | Forme[] | { [cle: string]: Forme };

const POINT: Forme = { x: 'nombre', y: 'nombre' };
const CONDITION = { 'presence?': 'presents|absents', 'mode?': 'normal|vacances', 'ete?': 'actif|inactif' };
const VALEUR = { 'position?': 'nombre', 'consigne?': 'nombre' };
const PHASE = 'petit_matin|reveil|journee|soiree|nuit';
const TYPE = 'lumiere|lumiere_switch|prise|capteur_climat|capteur_ouverture|bouton|volet|thermostat';

export const FORMES: Record<string, Forme> = {
  'pieces.yaml': { pieces: [{ id: 'texte', 'alias?': '*', nom: 'texte', ordre: 'nombre', 'plan?': { x: 'nombre', y: 'nombre', largeur: 'nombre', hauteur: 'nombre' } }] },
  'equipements.yaml': {
    equipements: [{
      id: 'texte', 'alias?': '*', nom: 'texte', pieceId: 'texte', type: TYPE, protocole: 'deconz|tydom|zigbee2mqtt',
      adresse: '*', 'murale?': 'booleen', 'plan?': '*',
    }],
  },
  'groupes.yaml': { groupes: [{ id: 'texte', 'alias?': '*', nom: 'texte', famille: 'lumieres|prises|volets', 'pieceId?': 'texte', membres: ['texte'] }] },
  'scenarios.yaml': {
    scenarios: [{
      id: 'texte', 'alias?': '*', nom: 'texte',
      quand: [{ 'phase?': PHASE, 'heure?': 'texte', 'presence?': 'presents|absents', 'lever?': { hiver: 'nombre', ete: 'nombre' }, 'bouton?': 'texte', 'appui?': 'simple|double' }],
      'rejeu?': [PHASE],
      'si?': { ...CONDITION, 'phases?': [PHASE], 'avant?': 'texte' },
      actions: [{
        'equipementId?': 'texte', 'groupeId?': 'texte', 'marche?': 'booleen', 'niveau?': 'nombre', ...VALEUR, 'inverser?': 'booleen',
        'variantes?': [{ si: CONDITION, ...VALEUR }], 'seulementAllumees?': 'booleen', 'sansRefermer?': 'booleen', 'sansRouvrir?': 'booleen',
      }],
    }],
  },
  'phases.yaml': {
    fuseau: 'Europe/Paris',
    phases: [{ cle: PHASE, 'ouvre?': 'texte', 'repos?': 'texte', 'vacances?': 'texte', 'ete?': 'texte', 'coucher?': { hiver: 'nombre', ete: 'nombre' } }],
  },
  'supervision.yaml': {
    zigbee: {
      pileFaiblePct: 'nombre', lienFaibleLqi: 'nombre', silenceClimatHeures: 'nombre', silenceOuvertureHeures: 'nombre',
      lumiereHorsReseauHeures: 'nombre', 'coordinateur?': { pieceId: 'texte', plan: '*' },
    },
    raspberryPi: { memoirePct: 'nombre', processeurPct: 'nombre', temperatureC: 'nombre', disquePct: 'nombre' },
    sauvegarde: { heureUtc: 'texte' },
    'ouvertures?': [{ equipementId: 'texte', alerteSecondes: 'nombre', 'rappelsSecondes?': ['nombre'], 'attenteRetourSecondes?': 'nombre' }],
  },
  'mesures.yaml': { mesures: [{ cle: 'player|nas', nom: 'texte', nomFreebox: 'texte' }] },
  'profils.yaml': { profils: [{ id: '*', 'alias?': 'texte', sujet: '*', couleur: 'jaune|bleu', role: 'administrateur|utilisateur|invite' }] },
  'energie.yaml': { tarifs: [{ depuis: 'texte', kwhEur: 'nombre', 'abonnementAnEur?': 'nombre' }] },
};

const TYPES: Record<string, string> = { texte: 'string', nombre: 'number', booleen: 'boolean' };

/** Ajoute à « inconnus » ce qui n'est pas prévu ; lève si le dessin est impossible. */
function controler(v: unknown, forme: Forme, chemin: string, inconnus: string[]): void {
  if (forme === '*') return;
  if (typeof forme === 'string') {
    if (forme in TYPES) {
      if (typeof v !== TYPES[forme]) throw new Error(`« ${chemin} » n’est pas lisible`);
    } else if (!forme.split('|').includes(String(v))) inconnus.push(`${chemin} : ${String(v)}`);
    return;
  }
  if (Array.isArray(forme)) {
    if (!Array.isArray(v)) throw new Error(`« ${chemin} » n’est pas une liste`);
    v.forEach((x) => controler(x, forme[0], chemin, inconnus));
    return;
  }
  if (!v || typeof v !== 'object' || Array.isArray(v)) throw new Error(`« ${chemin} » n’est pas lisible`);
  const objet = v as Record<string, unknown>;
  const connus = new Set<string>();
  for (const [cle, f] of Object.entries(forme)) {
    const nom = cle.replace('?', '');
    connus.add(nom);
    if (objet[nom] !== undefined && objet[nom] !== null) controler(objet[nom], f, nom, inconnus);
    else if (!cle.endsWith('?') && f !== '*') throw new Error(`« ${nom} » manque`);
  }
  inconnus.push(...Object.keys(objet).filter((k) => !connus.has(k)));
}

// --- Lecture -------------------------------------------------------------------

export interface Piece { id: string; nom: string; ordre: number; plan?: { x: number; y: number; largeur: number; hauteur: number } }
export interface Equipement { id: string; nom: string; pieceId: string; type: string; protocole: string; murale?: boolean }
export interface Groupe { id: string; nom: string; famille: string; pieceId?: string; membres: string[] }
export type Condition = { presence?: string; mode?: string; ete?: string; phases?: string[]; avant?: string };
type Valeurs = { position?: number; consigne?: number };
export type Action = Valeurs & {
  equipementId?: string; groupeId?: string; marche?: boolean; niveau?: number; inverser?: boolean;
  variantes?: (Valeurs & { si: Condition })[]; seulementAllumees?: boolean; sansRefermer?: boolean; sansRouvrir?: boolean;
};
export type Declencheur = { phase?: string; heure?: string; presence?: string; lever?: { hiver: number; ete: number }; bouton?: string; appui?: string };
export interface Scenario { id: string; nom: string; quand: Declencheur[]; rejeu?: string[]; si?: Condition; actions: Action[] }
export interface Phase { cle: string; ouvre?: string; repos?: string; vacances?: string; ete?: string; coucher?: { hiver: number; ete: number } }
export interface Supervision {
  zigbee: {
    pileFaiblePct: number; lienFaibleLqi: number; silenceClimatHeures: number; silenceOuvertureHeures: number;
    lumiereHorsReseauHeures: number; coordinateur?: { pieceId: string };
  };
  raspberryPi: { memoirePct: number; processeurPct: number; temperatureC: number; disquePct: number };
  sauvegarde: { heureUtc: string };
  ouvertures?: Ouverture[];
}
export type Ouverture = { equipementId: string; alerteSecondes: number; rappelsSecondes?: number[]; attenteRetourSecondes?: number };
export interface Mesure { cle: string; nom: string; nomFreebox: string }
export interface Profil { alias?: string; couleur: string; role: string }
export interface Tarif { depuis: string; kwhEur: number; abonnementAnEur?: number }

export interface Contenus {
  'pieces.yaml': { pieces: Piece[] };
  'equipements.yaml': { equipements: Equipement[] };
  'groupes.yaml': { groupes: Groupe[] };
  'scenarios.yaml': { scenarios: Scenario[] };
  'phases.yaml': { phases: Phase[] };
  'supervision.yaml': Supervision;
  'mesures.yaml': { mesures: Mesure[] };
  'profils.yaml': { profils: Profil[] };
  'energie.yaml': { tarifs: Tarif[] };
}

export type Element = { donnees?: unknown; erreur?: string; inconnus: string[] };

/** Un élément : ses données, ou pourquoi il ne se dessine pas. */
export function lireElement(nom: string, contenu: string): Element {
  const forme = FORMES[nom];
  if (!forme) return { inconnus: [nom] };
  const inconnus: string[] = [];
  try {
    const donnees: unknown = parse(contenu);
    controler(donnees, forme, nom, inconnus);
    return { donnees, inconnus };
  } catch (e) {
    return { erreur: (e as Error).message.split('\n')[0], inconnus };
  }
}

export type Lecture = { elements: Record<string, Element> } & {
  pieces: Piece[]; equipements: Equipement[]; groupes: Groupe[];
  /** Noms des équipements et des groupes. */
  noms: ReadonlyMap<string, string>;
};

export function lire(fichiers: { nom: string; contenu: string }[]): Lecture {
  const elements = Object.fromEntries(fichiers.map((f) => [f.nom, lireElement(f.nom, f.contenu)]));
  const de = <N extends keyof Contenus>(n: N) => elements[n]?.donnees as Contenus[N] | undefined;
  const pieces = [...(de('pieces.yaml')?.pieces ?? [])].sort((a, b) => a.ordre - b.ordre);
  const equipements = de('equipements.yaml')?.equipements ?? [];
  const groupes = de('groupes.yaml')?.groupes ?? [];
  const noms = new Map([...equipements, ...groupes].map((x) => [x.id, x.nom]));
  return { elements, pieces, equipements, groupes, noms };
}

export const nomDe = (l: Lecture, id?: string) => l.noms.get(id ?? '') ?? 'Équipement inconnu';

// --- Textes --------------------------------------------------------------------

export const NOMS_PHASES: Record<string, string> = {
  petit_matin: 'Petit matin', reveil: 'Réveil', journee: 'Journée', soiree: 'Soirée', nuit: 'Nuit',
};
export const ORDRE_PHASES = Object.keys(NOMS_PHASES);

const nombre = (n: number, decimales?: number) =>
  n.toLocaleString('fr-FR', decimales === undefined ? { maximumFractionDigits: 5 } : { minimumFractionDigits: decimales, maximumFractionDigits: decimales });
export const ecrit = nombre;

export const enMinutes = (t: string) => Number(t.slice(0, 2)) * 60 + Number(t.slice(3, 5));
/** « 7 h 45 », « 23 h ». */
export function heure(minutes: number): string {
  const m = ((minutes % 1440) + 1440) % 1440;
  const reste = m % 60;
  const suite = reste ? ' ' + String(reste).padStart(2, '0') : '';
  return `${Math.floor(m / 60)} h${suite}`;
}

export function duree(secondes: number): string {
  if (secondes < 60) return `${secondes} s`;
  if (secondes < 3600) return `${nombre(Math.round(secondes / 6) / 10)} min`;
  if (secondes < 48 * 3600) return `${nombre(Math.round(secondes / 360) / 10)} h`;
  return `${nombre(Math.round(secondes / 8640) / 10)} j`;
}

export function valeur(a: Action, v: Valeurs & { niveau?: number; marche?: boolean; inverser?: boolean } = a): string {
  if (v.marche !== undefined) return v.marche ? 'allumée' : 'éteintes';
  if (v.niveau !== undefined) return `${v.niveau} %`;
  if (v.consigne !== undefined) return `${nombre(v.consigne)} °C`;
  if (v.position !== undefined) {
    if (v.position === 0) return 'fermés';
    return v.position === 100 ? 'ouverts' : `ouverts à ${v.position} %`;
  }
  return v.inverser ? 'bascule' : 'action non reconnue';
}

/** « mode vacances, maison vide ». */
export function conditions(si: Condition | undefined, sauf: (keyof Condition)[] = []): string[] {
  if (!si) return [];
  const reste = Object.fromEntries(Object.entries(si).filter(([k]) => !sauf.includes(k as keyof Condition))) as Condition;
  const textes = CAUSES(reste);
  if (reste.phases?.length) textes.push(`pendant ${reste.phases.map((p) => NOMS_PHASES[p] ?? p).join(' ou ')}`);
  if (reste.avant) textes.push(`avant ${heure(enMinutes(reste.avant))}`);
  return textes;
}

export const PROTECTIONS: [keyof Action, string][] = [
  ['sansRefermer', 'Ne referme jamais un volet plus ouvert'],
  ['sansRouvrir', 'Ne rouvre jamais un volet plus fermé'],
  ['seulementAllumees', 'Seulement celles restées allumées'],
];

// --- Journée -------------------------------------------------------------------

/**
 * Coucher du soleil donné en exemple : la place de la maison n'est pas publiée,
 * ce sont les heures de Paris aux deux solstices (AD-101).
 */
export const COUCHER = { hiver: 16 * 60 + 56, ete: 21 * 60 + 58 };
export type Saison = keyof typeof COUCHER;

export type Tranche = { cle: string; de: number; a: number };

/** Les tranches de 0 h à 24 h ; la Soirée finit au plus tard 15 min avant la Nuit, comme dans le hub. */
export function journee(phases: Phase[], jour: 'ouvre' | 'repos', saison: Saison): Tranche[] {
  const par = new Map(phases.map((p) => [p.cle, p]));
  const nuit = par.get('nuit')?.[jour];
  const limite = nuit ? enMinutes(nuit) : 1440;
  const debuts = ORDRE_PHASES.flatMap((cle) => {
    const p = par.get(cle);
    if (p?.coucher) return [{ cle, de: Math.min(COUCHER[saison] + p.coucher[saison], limite - 15) }];
    return p?.[jour] ? [{ cle, de: enMinutes(p[jour]) }] : [];
  });
  if (!debuts.length) return [];
  const tranches = debuts.map((d, i) => ({ ...d, a: debuts[i + 1]?.de ?? 1440 }));
  return [{ cle: debuts.at(-1)!.cle, de: 0, a: debuts[0].de }, ...tranches].filter((t) => t.a > t.de);
}

export type Famille = 'lumieres' | 'volets' | 'chauffage';
/** Une phase, « absents », « presents » ou « autre ». */
export type Colonne = string;

export function famille(a: Action): Famille {
  const valeurs = [a, ...(a.variantes ?? [])];
  if (valeurs.some((v) => v.position !== undefined)) return 'volets';
  return valeurs.some((v) => v.consigne !== undefined) ? 'chauffage' : 'lumieres';
}

/** Où va un déclencheur dans la grille, et l'heure à écrire s'il en a une (AD-101). */
export function place(d: Declencheur, phases: Phase[]): { colonne: Colonne; heure?: string } {
  if (d.phase && d.phase in NOMS_PHASES) return { colonne: d.phase };
  if (d.presence === 'absents' || d.presence === 'presents') return { colonne: d.presence };
  if (d.lever) {
    const { hiver, ete } = d.lever;
    const min = hiver === ete ? `${Math.abs(hiver)}` : `${Math.abs(hiver)} à ${Math.abs(ete)}`;
    return { colonne: 'journee', heure: `Lever du soleil ${hiver < 0 ? '−' : '+'} ${min} min` };
  }
  if (d.heure) {
    // La Soirée bouge avec la saison : son milieu d'année sert de repère.
    const tranches = journee(phases, 'ouvre', 'hiver');
    const soir = journee(phases, 'ouvre', 'ete').find((t) => t.cle === 'soiree')?.de;
    const hiver = tranches.find((t) => t.cle === 'soiree')?.de;
    const m = enMinutes(d.heure);
    let colonne = tranches.find((t) => m >= t.de && m < t.a)?.cle ?? 'autre';
    if (colonne === 'soiree' && soir !== undefined && hiver !== undefined && m < (soir + hiver) / 2) colonne = 'journee';
    return { colonne, heure: heure(m) };
  }
  return { colonne: 'autre' };
}

// --- Profils et tarif ----------------------------------------------------------

/** « adulte-v » donne « Adulte V ». */
export function nomProfil(p: Profil, rang: number): string {
  if (!p.alias) return `Profil ${rang + 1}`;
  const mots = p.alias.split('-').map((m) => (m.length === 1 ? m.toUpperCase() : m)).join(' ');
  return mots.charAt(0).toUpperCase() + mots.slice(1);
}

const F_DATE = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' });
export const dateEcrite = (iso: string) => {
  const t = Date.parse(iso);
  return Number.isNaN(t) ? iso : F_DATE.format(t).replace(/^1 /, '1er ');
};

/** Écart en pour cent avec le tarif précédent. */
export const variation = (tarifs: Tarif[], i: number) => (i ? (tarifs[i].kwhEur / tarifs[i - 1].kwhEur - 1) * 100 : null);

export const pourcent = (v: number) => `${v < 0 ? '−' : '+'}${nombre(Math.abs(v), 1)} %`;

/** Sous le nom de l'élément, dans la liste. */
export function resume(nom: string, e: Element | undefined): string {
  const d = e?.donnees as Record<string, unknown[]> | undefined;
  if (!d) return nom;
  if (nom === 'supervision.yaml') return 'Seuils et délais';
  const [mot, liste] = Object.entries(d).find(([, v]) => Array.isArray(v)) ?? ['', []];
  const n = liste.length;
  return `${n} ${n > 1 ? mot : mot.replace(/s$/, '')}`.replace('equipement', 'équipement').replace('scenario', 'scénario').replace('piece', 'pièce').replace('mesure', 'appareil');
}
