// Vue « Technique » de l'onglet État (E06 AD-21 à AD-24) : ce que le hub
// surveille de l'installation, à des places fixes.
import { etatEquipement, nombre as decimal, petitEcran } from './affichage.ts';
import { degres } from './chauffage.ts';
import { bilanDe, lignesDEquipements, type Bilan, type Constat, type EtatMaison, type LigneEquipement, type Niveau } from './etat.ts';
import type { Role } from './role';
import type { Alerte, Equipement, MesureTechnique } from './types';

/** Les trois vues et la configuration, pour l'administrateur : tablette ou ordinateur, version web,
 *  à la maison ou à distance si le hub l'ouvre (AD-21, AD-29, AD-64). */
export function vuesTechniques(
  role: Role | null,
  web: boolean,
  ecran: { width: number; height: number },
  voie: string | null,
  techniqueADistance: boolean | undefined,
): boolean {
  if (role !== 'admin' || !web || petitEcran(ecran)) return false;
  return voie === 'locale' || !!techniqueADistance;
}

/**
 * Places du schéma. En haut, les services en ligne : AWS, puis Firebase et
 * MongoDB Atlas ; « api_distante » et « comptes_distants » sont prévues.
 */
export const HAUT = ['acces_distant', 'api_distante', 'comptes_distants', 'notifications', 'historique'];
export const PI = ['raspberry_pi', 'hub', 'mosquitto', 'zigbee2mqtt', 'deconz'];
export const DROITE = ['nas', 'tydom', 'linky'];
const PLACEES = new Set([...HAUT, ...PI, ...DROITE, 'freebox', 'player']);

export interface Composant extends Constat {
  /** Ligne sous le nom, sur le schéma. */
  resume: string;
  mesure?: MesureTechnique;
}

export interface EtatTechnique {
  composants: Map<string, Composant>;
  /** Clés que l'application ne connaît pas (AD-24). */
  autres: Composant[];
  soucis: Constat[];
  bilan: Bilan;
}

const POIDS: Record<Niveau, number> = { panne: 0, surveiller: 1, sans: 2, gris: 3, ok: 4 };
const niveauDe = (a: Alerte): Niveau => (a.gravite === 'alerte' ? 'surveiller' : 'panne');
/** Ce qui ne se lit plus quand un composant tombe (AD-23). */
const DEPEND: Record<string, string> = { nas: 'freebox', zigbee2mqtt: 'mosquitto' };

const nombre = (n: number, mot: string) => `${n} ${mot}${n > 1 ? 's' : ''}`;
const hm = (iso: string) => new Date(iso).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' });

function resumeSain(m: MesureTechnique, equipements: Equipement[]): string {
  const siens = equipements.filter((e) => e.protocole === m.cle);
  switch (m.cle) {
    case 'acces_distant':
      return 'Liaison avec AWS ouverte';
    case 'freebox':
      return !m.connexion || m.connexion === 'up' ? 'Internet connecté' : 'Internet non connecté';
    case 'raspberry_pi':
      return [m.pi?.memoirePct !== undefined && `${m.pi.memoirePct} % mémoire`, m.pi?.temperatureC !== undefined && `${m.pi.temperatureC} °C`]
        .filter(Boolean)
        .join(', ') || 'Répond';
    case 'deconz':
    case 'zigbee2mqtt':
      return `${siens.filter((e) => e.disponibilite === 'disponible').length} équipements Zigbee sur ${siens.length}`;
    case 'tydom': {
      const volets = siens.filter((e) => e.type === 'volet').length;
      const chauffages = siens.filter((e) => e.type === 'thermostat').length;
      return [volets && nombre(volets, 'volet'), chauffages && nombre(chauffages, 'chauffage')].filter(Boolean).join(', ') || 'Répond';
    }
    case 'linky':
      return m.misAJour ? 'Relevé à jour' : 'Premier relevé attendu';
    default:
      return 'Répond';
  }
}

/** La place prise dans MongoDB, écrite en Mo comme chez Atlas (E06 AD-104). */
export function placeDeLaBase(base: NonNullable<MesureTechnique['base']>) {
  const mo = (octets: number) => (octets / 2 ** 20).toLocaleString('fr-FR', { maximumFractionDigits: 2 });
  const part = base.offertsOctets ? Math.min(1, base.utiliseOctets / base.offertsOctets) : 0;
  return {
    utilise: `${mo(base.utiliseOctets)} Mo`,
    offerts: `${mo(base.offertsOctets)} Mo`,
    part,
    pourcent: `${(part * 100).toLocaleString('fr-FR', { maximumFractionDigits: 1 })} %`,
  };
}

/** Ce que le détail de l'historique ajoute : le dernier envoi et ce qui attend. */
export function envoisDe(m: MesureTechnique, heure: (iso: string) => string): string[] {
  if (m.cle !== 'historique') return [];
  const n = m.enAttente;
  let attente = '';
  if (n === 0) attente = 'Aucune mesure en attente';
  else if (n !== undefined) attente = `${nombre(n, 'mesure')} en attente d'envoi`;
  return [m.misAJour ? `Dernier envoi : ${heure(m.misAJour)}` : '', attente].filter(Boolean);
}

/** Ce qu'un équipement qui répond dit de lui ; vide pour un bouton. */
function valeurLue(e: Equipement): string {
  const { temperature, humidite, ouvert, consigne, regime } = e.etat;
  const lue = temperature === undefined ? '' : degres(temperature);
  switch (e.type) {
    case 'bouton':
      return '';
    case 'capteur_climat':
      return [lue, humidite !== undefined && `humidité ${decimal(Math.round(humidite))} %`].filter(Boolean).join(', ');
    case 'capteur_ouverture':
      if (ouvert === undefined) return '';
      return ouvert ? 'Ouverte' : 'Fermée';
    case 'thermostat':
      if (regime === 'arret') return [lue, 'arrêté'].filter(Boolean).join(', ');
      return [lue, consigne !== undefined && `consigne ${degres(consigne)}`].filter(Boolean).join(', ');
    default:
      return etatEquipement(e, false);
  }
}

/** Les équipements menés par une passerelle, avec leur statut : ceux qui ne vont pas d'abord (AD-24). */
export function equipementsDe(cle: string, equipements: Equipement[], etat: EtatMaison): LigneEquipement[] {
  const siens = equipements.filter((e) => e.protocole === cle);
  return lignesDEquipements(siens, etat).map((ligne) => {
    const e = siens.find((x) => x.id === ligne.constat.id)!;
    const valeur = ligne.constat.niveau === 'ok' ? valeurLue(e) : '';
    return valeur ? { ...ligne, constat: { ...ligne.constat, texte: `${ligne.constat.texte} · ${valeur}` } } : ligne;
  });
}

export function etatTechnique(
  mesures: MesureTechnique[],
  alertes: Alerte[],
  equipements: Equipement[],
  version: string | undefined,
): EtatTechnique {
  const injoignable = (cle: string) => mesures.some((m) => m.cle === cle && m.etat === 'injoignable');
  const soucis: Constat[] = [];
  const composants = new Map<string, Composant>();
  const autres: Composant[] = [];

  for (const m of mesures) {
    if (m.cle === 'player') continue; // la télévision est dans la vue Maison
    const base = { id: m.cle as string, nom: m.nom, mesure: m };
    let c: Composant;
    const cause = DEPEND[m.cle];
    if (cause && injoignable(cause)) {
      c = { ...base, niveau: 'sans', texte: 'Sans nouvelles', resume: 'Sans nouvelles' };
    } else {
      const siennes = alertes.filter((a) => a.cible?.genre === 'mesure' && a.cible.id === m.cle);
      const lignes: Constat[] = siennes.map((a) => ({ id: m.cle, nom: m.nom, niveau: niveauDe(a), texte: a.message, depuis: a.ouverteLe }));
      if (m.etat === 'injoignable' && !lignes.some((l) => l.niveau === 'panne')) {
        lignes.push({ id: m.cle, nom: m.nom, niveau: 'panne', texte: `${m.nom} ne répond plus`, depuis: m.depuis });
      }
      if (m.etat === 'degradee' && !lignes.length) {
        lignes.push({ id: m.cle, nom: m.nom, niveau: 'surveiller', texte: 'Fonctionne mal', depuis: m.depuis });
      }
      lignes.sort((a, b) => POIDS[a.niveau] - POIDS[b.niveau]);
      soucis.push(...lignes);
      const pire = lignes[0];
      if (pire) {
        const depuis = m.depuis ?? pire.depuis;
        const resume = m.etat === 'injoignable' ? ['Injoignable', depuis && `depuis ${hm(depuis)}`].filter(Boolean).join(' ') : pire.texte;
        c = { ...base, niveau: pire.niveau, texte: pire.texte, depuis: pire.depuis, resume };
      } else if (!m.etat) {
        c = { ...base, niveau: 'gris', texte: 'Pas encore de nouvelles', resume: 'Pas encore de nouvelles' };
      } else {
        const resume = resumeSain(m, equipements);
        c = { ...base, niveau: 'ok', texte: resume, resume };
      }
    }
    if (PLACEES.has(m.cle)) composants.set(m.cle, c);
    else autres.push(c);
  }

  // Une alerte sans cible est celle du hub ; une cible sans mesure reste visible.
  const hub: Constat[] = alertes
    .filter((a) => !a.cible)
    .map((a) => ({ id: 'hub', nom: 'Hub NestorIA', niveau: niveauDe(a), texte: a.message, depuis: a.ouverteLe }));
  hub.sort((a, b) => POIDS[a.niveau] - POIDS[b.niveau]);
  const resume = hub[0]?.texte ?? (version || 'Répond');
  composants.set('hub', { id: 'hub', nom: 'Hub NestorIA', niveau: hub[0]?.niveau ?? 'ok', texte: resume, resume, depuis: hub[0]?.depuis });
  soucis.push(...hub);
  const lues = new Set(mesures.filter((m) => m.cle !== 'player').map((m) => m.cle as string));
  for (const a of alertes) {
    if (a.cible?.genre === 'mesure' && !lues.has(a.cible.id)) {
      soucis.push({ id: a.cible.id, nom: a.cible.id === 'player' ? 'Player Freebox' : 'Autre composant', niveau: niveauDe(a), texte: a.message, depuis: a.ouverteLe });
    }
  }
  soucis.sort((a, b) => POIDS[a.niveau] - POIDS[b.niveau]);
  return { composants, autres, soucis, bilan: bilanDe(soucis) };
}
