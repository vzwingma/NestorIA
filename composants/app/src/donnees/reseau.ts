// Adresse du hub, fixée à la construction (E06 AD-6), et accès au réseau local
// d'Android 17.
import { PermissionsAndroid, Platform, type Permission } from 'react-native';
import { estLeHub } from '../domaine/acces';
import { baseDuJeton } from '../domaine/appairage';

export const HUB = Platform.OS === 'web' ? '' : (process.env.EXPO_PUBLIC_HUB_URL ?? '');

/** API du hub en HTTPS, pour un téléphone appairé (E05 AD-53). Vide sans
 *  l'autorité de la maison, et sur le web. */
export const HUB_HTTPS = Platform.OS === 'web' ? '' : (process.env.EXPO_PUBLIC_HUB_HTTPS_URL ?? '');

/** Base où ce jeton peut partir ; null : nulle part. */
export const baseDe = (jeton: string) => baseDuJeton(jeton, HUB, HUB_HTTPS);

/** Le hub est-il là ? Demandé sans jeton, en 1 s au plus (AD-15). La version
 *  web en ligne n'a pas d'accès local ; celle des parcours de test, si. */
export async function hubReconnu(distant: boolean, base: string = HUB): Promise<boolean> {
  if (Platform.OS === 'web') return !distant;
  const abandon = new AbortController();
  const minuterie = setTimeout(() => abandon.abort(), 1000);
  try {
    const r = await fetch(`${base}/`, { signal: abandon.signal });
    return estLeHub(r.status, await r.json());
  } catch {
    return false;
  } finally {
    clearTimeout(minuterie);
  }
}

export async function accesReseauLocal(): Promise<boolean> {
  if (Platform.OS !== 'android' || Number(Platform.Version) < 37) return true;
  const r = await PermissionsAndroid.request('android.permission.ACCESS_LOCAL_NETWORK' as Permission);
  return r === PermissionsAndroid.RESULTS.GRANTED;
}
