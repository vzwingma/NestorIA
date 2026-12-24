// La version web garde l'icône jaune (E06 AD-14).
import type { Couleur } from '../domaine/types';

export function suivreLaCouleur(_couleur: Couleur): Promise<void> {
  // Rien à changer dans un navigateur.
  return Promise.resolve();
}
