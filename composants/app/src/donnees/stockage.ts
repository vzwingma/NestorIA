// Ce que le téléphone garde (arch-epic E06, « Data schema ») : les jetons chiffrés
// par le Keystore, le reste dans des fichiers privés de l'application.
import { File, Paths } from 'expo-file-system';
import * as SecureStore from 'expo-secure-store';

/** « jeton » : accès à la maison ; « google » : renouvellement de l'accès distant ;
 *  « courriel » : adresse du compte connecté, montrée dans Réglages ; « invite » : pass d'un invité (E07). */
export type Secret = 'jeton' | 'google' | 'courriel' | 'invite';

export const lireSecret = (cle: Secret) => SecureStore.getItemAsync(cle);
export const garderSecret = (cle: Secret, v: string) => SecureStore.setItemAsync(cle, v);
export const effacerSecret = (cle: Secret) => SecureStore.deleteItemAsync(cle);

export async function lire<T>(nom: string): Promise<T | null> {
  try {
    const f = new File(Paths.document, `${nom}.json`);
    return f.exists ? (JSON.parse(await f.text()) as T) : null;
  } catch {
    return null;
  }
}

export function effacer(nom: string): void {
  try {
    const f = new File(Paths.document, `${nom}.json`);
    if (f.exists) f.delete();
  } catch {
    // Le fichier reste privé à l'application.
  }
}

export function garder(nom: string, valeur: unknown): void {
  try {
    const f = new File(Paths.document, `${nom}.json`);
    if (!f.exists) f.create();
    f.write(JSON.stringify(valeur));
  } catch {
    // Sans conséquence : la valeur sera relue du hub.
  }
}
