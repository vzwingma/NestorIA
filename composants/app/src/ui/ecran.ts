import { Dimensions } from 'react-native';
import { petitEcran } from '../domaine/affichage';

// Web et tablette en paysage ; le téléphone, même couché, reste sur une colonne.
export const ecranLarge = ({ width, height }: { width: number; height: number }) => width >= 900 && width > height;

/** Téléphone : c'est l'écran de l'appareil qui compte, pas la fenêtre (E06 AD-21). */
export const telephone = () => petitEcran(Dimensions.get('screen'));
