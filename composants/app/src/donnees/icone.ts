// L'icône suit le profil (E06 AD-14) : jaune à l'installation, changée
// seulement quand la couleur diffère. Un échec est sans effet.
import { getAppIconName, setAlternateAppIcon, supportsAlternateIcons } from 'expo-alternate-app-icons';
import type { Couleur } from '../domaine/types';

export async function suivreLaCouleur(couleur: Couleur): Promise<void> {
  try {
    const voulue = couleur === 'bleu' ? 'Bleu' : null;
    if (supportsAlternateIcons && getAppIconName() !== voulue) await setAlternateAppIcon(voulue);
  } catch {
    // L'icône reste celle d'avant.
  }
}
