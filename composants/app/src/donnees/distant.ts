// Adresses de l'accès distant, fixées dans l'APK à la construction (E06 AD-18).
import { lireDistant, type Distant } from '../domaine/acces';

function lire(): Distant | null {
  try {
    return lireDistant(JSON.parse(process.env.EXPO_PUBLIC_DISTANT ?? 'null'));
  } catch {
    return null;
  }
}

/** Une promesse, comme dans la version web, qui lit un fichier du site. */
export const chargerDistant = () => Promise.resolve(lire());
