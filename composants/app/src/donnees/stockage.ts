// Ce que le téléphone garde (arch-epic E06, « Data schema ») : le jeton chiffré
// par le Keystore, le reste dans des fichiers privés de l'application.
import { File, Paths } from 'expo-file-system';
import * as SecureStore from 'expo-secure-store';

const CLE = 'jeton';

export const lireJeton = () => SecureStore.getItemAsync(CLE);
export const garderJeton = (j: string) => SecureStore.setItemAsync(CLE, j);
export const effacerJeton = () => SecureStore.deleteItemAsync(CLE);

export async function lire<T>(nom: string): Promise<T | null> {
  try {
    const f = new File(Paths.document, `${nom}.json`);
    return f.exists ? (JSON.parse(await f.text()) as T) : null;
  } catch {
    return null;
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
