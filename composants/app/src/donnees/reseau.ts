// Adresse du hub, fixée à la construction (E06 AD-6), et accès au réseau local
// d'Android 17.
import { PermissionsAndroid, Platform, type Permission } from 'react-native';

export const HUB = Platform.OS === 'web' ? '' : (process.env.EXPO_PUBLIC_HUB_URL ?? '');

export async function accesReseauLocal(): Promise<boolean> {
  if (Platform.OS !== 'android' || Number(Platform.Version) < 37) return true;
  const r = await PermissionsAndroid.request('android.permission.ACCESS_LOCAL_NETWORK' as Permission);
  return r === PermissionsAndroid.RESULTS.GRANTED;
}
