// Jetons de DESIGN.md.
import type { Couleur } from './domaine/types';

export const c = {
  fond: '#0B1326',
  bandeau: '#182033',
  surface: '#222A3D',
  controle: '#2D3449',
  trait: '#33405F',
  encre: '#ECEDEE',
  encreDouce: '#AEB6C2',
  voletOuvert: '#56647F',
  blanc: '#FFFFFF',
  presents: '#7FD6A4',
  absents: '#7D879A',
  attention: '#F5C727',
  aVenir: '#8FD0F4',
  neutre: '#C3CAD6',
  /** Barres de l'an dernier (E08). */
  autre: '#66738F',
  /** Volet ouvert dans l'historique (E06 AD-88). */
  volet: '#8595B5',
  panne: '#34101A',
  panneEncre: '#FFD7D7',
  panneIcone: '#FFB4B4',
  panneTrait: '#7A3B48',
  enLigne: '#1F6B3E',
  enLigneEncre: '#D6FFE4',
  horsLigne: '#7A2432',
  horsLigneEncre: '#FFE1E1',
};

/** Les autres pièces d'une comparaison (E06 AD-98) : ni le jaune ni le bleu des accents. */
export const comparaison = ['#D95926', '#199E70', '#9085E9', '#E66767', '#008300', '#D55181'];

/** Les sujets de l'historique qui ne sont pas des pièces (E06 AD-103). */
export const sujets = {
  chauffage: { fond: '#FF8A65', encre: '#2A0E04' },
  electricite: { fond: '#B39DFF', encre: '#160B33' },
};

export const accents: Record<Couleur, { fond: string; encre: string }> = {
  jaune: { fond: '#F5C727', encre: '#1A1503' },
  bleu: { fond: '#5CB8FF', encre: '#04192B' },
};

export const phases: Record<string, { fond: string; encre: string; bouton: string; boutonEncre: string }> = {
  petit_matin: { fond: '#26315C', encre: '#E6EAF8', bouton: '#38457A', boutonEncre: '#E6EAF8' },
  reveil: { fond: '#F7B98B', encre: '#3A1C0C', bouton: '#3A1C0C', boutonEncre: '#F7B98B' },
  journee: { fond: '#8CCBEA', encre: '#0B2A3A', bouton: '#0B2A3A', boutonEncre: '#8CCBEA' },
  soiree: { fond: '#5C2A4E', encre: '#FFEFE2', bouton: '#FFEFE2', boutonEncre: '#5C2A4E' },
  nuit: { fond: '#0E1320', encre: '#C9CEDA', bouton: '#1E2638', boutonEncre: '#C9CEDA' },
  inconnue: { fond: '#0B1326', encre: '#ECEDEE', bouton: '#222A3D', boutonEncre: '#ECEDEE' },
};
