// Types de l'API, générés depuis le contrat du hub (E06 AD-2).
import type { AlerteAffichee } from './alertes';
import type { components, operations } from '../api/schema';

type S = components['schemas'];
export type Piece = S['Piece'];
export type Equipement = S['Equipement'];
export type Groupe = S['Groupe'];
export type Statut = S['Statut'];
export type Alerte = S['Alerte'];
export type CarteZigbee = S['CarteZigbee'];
export type EntreeJournal = S['EntreeJournal'];
export type MesureTechnique = S['MesureTechnique'];
/** Réponse de `GET /api/v1/configuration`. */
export type Configuration = operations['lireConfiguration']['responses'][200]['content']['application/json'];
export type ResultatGroupe = S['ResultatGroupe'];
export type Capacite = S['Capacite'];
export type LimitesConsigne = S['Limites']['consigne'];
export type Couleur = 'jaune' | 'bleu';

/** Ce que le hub a donné à la dernière lecture réussie. */
export interface Maison {
  pieces: Piece[];
  equipements: Equipement[];
  groupes: Groupe[];
  statuts: Statut[];
  /** Une ouverture n'y a qu'une alerte (E06 AD-105). */
  alertes: AlerteAffichee[];
  /** Lumières coupées au mur, données par le hub. */
  coupeesAuMur?: string[];
  /** Le hub ouvre les vues techniques à distance (E06 AD-29). */
  techniqueADistance?: boolean;
  luLe: string;
}

/** Réponse de `GET /api/v1/maison` (E05 story 3). */
export type MaisonRecue = Omit<Maison, 'luLe' | 'alertes'> & { alertes: Alerte[]; version: string };
