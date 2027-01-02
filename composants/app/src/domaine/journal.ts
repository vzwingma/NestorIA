// Le journal du hub en phrases (E06 AD-74). Rien n'est caché : ce que
// l'application ne connaît pas s'écrit tel quel.
import { heure, nombre, pluriel } from './affichage.ts';
import type { EntreeJournal, Equipement, Groupe } from './types';

export type FiltreJournal = 'commandes' | 'scenarios' | 'refus';

export interface LigneJournal {
  cle: string;
  heure: string;
  jour: string;
  filtre: FiltreJournal;
  titre: string;
  detail: string;
  auteur: 'vous' | 'autre' | 'scenario';
  echec: boolean;
}

export interface Contexte {
  equipements: Equipement[];
  groupes: Groupe[];
  /** Nom de chaque scénario, par identifiant. */
  scenarios: ReadonlyMap<string, string>;
  /** Alias du profil connecté. */
  alias: string;
  maintenant: Date;
}

const MOTIFS: Record<string, string> = {
  annulee: 'interrompu',
  code_faux: 'code faux',
  demande_absente: 'aucune demande en attente',
  expiree: 'délai dépassé',
  notification_impossible: 'code non envoyé',
  trop_de_commandes: 'trop de commandes',
  code_invalide: 'code déjà utilisé ou terminé',
  capacite_absente: 'commande impossible pour cet équipement',
  conditions_non_remplies: 'conditions non remplies',
  corps_trop_grand: 'demande invalide',
  coupee_au_mur: 'coupée au mur',
  horloge_non_synchronisee: 'hub pas à l’heure',
  hors_perimetre_distant: 'fermé à distance',
  injoignable: 'injoignable',
  introuvable: 'inconnu du hub',
  journal_indisponible: 'journal du hub indisponible',
  manque: 'manqué, hub arrêté ou en retard',
  membres_en_echec: 'un équipement au moins n’a pas suivi',
  pass_termine: 'accès invité terminé',
  releve_en_cours: 'un relevé est déjà en cours',
  remplacee: 'remplacée par une commande plus récente',
  requete_invalide: 'demande invalide',
  role_insuffisant: 'profil insuffisant',
  compte_sans_profil: 'compte sans profil',
  compte_deja_rattache: 'compte déjà rattaché',
  sans_accuse: 'pas de réponse',
  thermostat_arrete: 'chauffage arrêté',
  trop_d_invites: 'trop d’invités',
  valeur_invalide: 'valeur refusée',
};
const CANAUX: Record<string, string> = { locale: 'à la maison', distante: 'à distance', ia: 'par l’IA', signal: 'par Signal' };
const MODES: Record<string, string> = { normal: 'Normal', vacances: 'Vacances' };

const INVITES: Record<string, string> = {
  invite_cree: 'créé', invite_code: 'nouveau code', invite_relie: 'utilisé', invite_retire: 'retiré',
};

const motifDe = (e: EntreeJournal) => (e.motif ? (MOTIFS[e.motif] ?? e.motif) : '');
const texteDe = (v: unknown) => (typeof v === 'string' ? v : JSON.stringify(v) ?? '');

/** « allumées », « à 40 % », « 19,5 °C ». */
function valeurDe(e: EntreeJournal): string {
  const v = e.valeur;
  const s = e.groupeId ? 's' : '';
  if (typeof v === 'boolean') {
    if (e.capacite === 'marche') return `${v ? 'allumée' : 'éteinte'}${s}`;
    if (e.capacite === 'ouvert') return `${v ? 'ouvert' : 'fermé'}${s}`;
  }
  if (typeof v === 'number') {
    if (e.capacite === 'consigne') return `${nombre(v)} °C`;
    if (e.capacite === 'niveau' || e.capacite === 'position') return `à ${v} %`;
  }
  return [e.capacite, v !== undefined && texteDe(v)].filter(Boolean).join(' ');
}

/** Ce qui est visé, et ce qui a été demandé. */
function sujetDe(e: EntreeJournal, c: Contexte): { quoi: string; demande: string } {
  const nomDe = (liste: { id: string; nom: string }[], id?: string) => liste.find((x) => x.id === id)?.nom ?? id ?? 'Équipement inconnu';
  const scenario = c.scenarios.get(e.scenarioId ?? '') ?? 'Un scénario';
  switch (e.action) {
    case 'commande':
    case 'commande_groupe':
      return { quoi: e.groupeId ? nomDe(c.groupes, e.groupeId) : nomDe(c.equipements, e.equipementId), demande: valeurDe(e) };
    case 'demande_volets': {
      const volets = e.groupeId ? nomDe(c.groupes, e.groupeId) : e.equipementId ? nomDe(c.equipements, e.equipementId) : 'Volets';
      return { quoi: volets, demande: [valeurDe(e), 'à confirmer par code'].filter(Boolean).join(', ') };
    }
    case 'execution':
      return { quoi: scenario, demande: 'exécuté' };
    case 'etat_scenario':
      return { quoi: scenario, demande: ({ actif: 'activé', inactif: 'désactivé' } as Record<string, string>)[texteDe(e.valeur)] ?? texteDe(e.valeur) };
    case 'mode':
      return { quoi: 'Mode', demande: MODES[texteDe(e.valeur)] ?? texteDe(e.valeur) };
    case 'ete':
      return { quoi: 'Été', demande: ({ actif: 'oui', inactif: 'non' } as Record<string, string>)[texteDe(e.valeur)] ?? texteDe(e.valeur) };
    case 'laisser_ouvert':
      return { quoi: e.equipementId ? nomDe(c.equipements, e.equipementId) : 'Ouverture', demande: 'rappels arrêtés' };
    case 'notifications':
      return { quoi: 'Notifications d’un téléphone', demande: e.valeur === false ? 'coupées' : 'activées' };
    case 'releve_maillage':
      return { quoi: 'Relevé Zigbee', demande: 'demandé' };
    default:
      if (INVITES[e.action]) return { quoi: 'Accès invité', demande: INVITES[e.action] };
      if (e.action.startsWith('requete_refusee ')) return { quoi: 'Demande refusée', demande: e.action.slice(16) };
      return { quoi: e.action, demande: valeurDe(e) };
  }
}

function filtreDe(e: EntreeJournal): FiltreJournal {
  if (e.resultat === 'refus') return 'refus';
  return e.type === 'scenario' || e.nature === 'regle' ? 'scenarios' : 'commandes';
}

function jourDe(d: Date, maintenant: Date): string {
  const hier = new Date(maintenant.getFullYear(), maintenant.getMonth(), maintenant.getDate() - 1);
  if (d.toDateString() === maintenant.toDateString()) return 'Aujourd’hui';
  if (d.toDateString() === hier.toDateString()) return 'Hier';
  return `Le ${d.toLocaleDateString('fr-FR', { day: '2-digit', month: '2-digit' })}`;
}

function auteurDe(e: EntreeJournal, c: Contexte): { auteur: LigneJournal['auteur']; nom: string } {
  if (e.nature === 'regle') {
    const nom = c.scenarios.get(e.scenarioId ?? '');
    return { auteur: 'scenario', nom: e.type === 'scenario' || !nom ? 'Scénario' : `Scénario « ${nom} »` };
  }
  const alias = e.auteur?.alias;
  if (alias && alias === c.alias) return { auteur: 'vous', nom: 'Vous' };
  return { auteur: 'autre', nom: alias ?? (e.auteur?.role === 'invite' ? 'Invité' : 'Inconnu') };
}

/** Les membres d'un groupe ne font qu'une ligne avec lui, sauf ceux en échec. */
export function lignesDuJournal(entrees: EntreeJournal[], c: Contexte): LigneJournal[] {
  const membres = new Map<string, number>();
  const groupes = new Set<string>();
  for (const e of entrees) {
    if (!e.commandeId) continue;
    if (e.groupeId) groupes.add(e.commandeId);
    else membres.set(e.commandeId, (membres.get(e.commandeId) ?? 0) + 1);
  }
  const gardees = entrees.filter((e) => e.groupeId || !e.commandeId || !groupes.has(e.commandeId) || e.resultat === 'echec');
  return gardees.map((e, i) => {
    const { quoi, demande } = sujetDe(e, c);
    const { auteur, nom } = auteurDe(e, c);
    const reussi = e.resultat === 'succes';
    const refusee = e.action.startsWith('requete_refusee ');
    const raison = motifDe(e) || (e.resultat === 'echec' ? 'pas abouti' : 'refusé');
    const suite = reussi ? demande : raison;
    let compte = 0;
    if (e.groupeId && e.commandeId) compte = membres.get(e.commandeId) ?? 0;
    else if (e.type === 'scenario' && typeof e.valeur === 'number') compte = e.valeur;
    const date = new Date(e.heure);
    return {
      cle: `${e.heure}-${entrees.length - i}`,
      heure: heure(e.heure),
      jour: jourDe(date, c.maintenant),
      filtre: filtreDe(e),
      titre: refusee ? quoi : `${quoi} : ${suite}`,
      detail: [
        nom,
        CANAUX[e.origine.canal],
        refusee && raison,
        !reussi && e.type !== 'scenario' && demande && (refusee ? demande : `demandé : ${demande}`),
        e.prevueLe && `prévu à ${heure(e.prevueLe)}`,
        compte > 0 && pluriel(compte, 'équipement'),
      ].filter(Boolean).join(' · '),
      auteur,
      echec: e.resultat === 'echec',
    };
  });
}
