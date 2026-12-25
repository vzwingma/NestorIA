// Les notifications d'Android (E06 AD-41, AD-47) : permission, canaux, adresse
// Firebase native et appui. Ni compte ni service d'envoi d'Expo.
import Constants from 'expo-constants';
import { randomUUID } from 'expo-crypto';
import * as Notifications from 'expo-notifications';
import { Linking } from 'react-native';
import { alerteDe, CANAUX, type Permission } from '../domaine/notifications';

export interface Appui {
  alerte: string;
  texte: string;
}

/** Absent d'un APK construit sans google-services.json. */
export const disponible = Constants.expoConfig?.extra?.notifications === true;

export const identifiant = () => randomUUID();

if (disponible) {
  // Application à l'écran : la pastille de l'onglet Alertes suffit.
  Notifications.setNotificationHandler({
    handleNotification: () => Promise.resolve({ shouldShowBanner: false, shouldShowList: false, shouldPlaySound: false, shouldSetBadge: false }),
  });
}

const lireReponse = (p: { granted: boolean; canAskAgain: boolean }): Permission => {
  if (p.granted) return 'accordee';
  return p.canAskAgain ? 'a-demander' : 'refusee';
};

export const permission = async () => lireReponse(await Notifications.getPermissionsAsync());

/** Les canaux d'abord : Android ne demande la permission qu'à partir d'un canal. */
async function creerCanaux() {
  for (const c of CANAUX) {
    await Notifications.setNotificationChannelAsync(c.id, {
      name: c.nom,
      importance: c.son ? Notifications.AndroidImportance.HIGH : Notifications.AndroidImportance.LOW,
      lockscreenVisibility: Notifications.AndroidNotificationVisibility.PRIVATE,
      sound: c.son ? 'default' : null,
    });
  }
}

export async function demander(): Promise<Permission> {
  await creerCanaux();
  return lireReponse(await Notifications.requestPermissionsAsync());
}

export async function adresse(): Promise<string | null> {
  try {
    await creerCanaux();
    return String((await Notifications.getDevicePushTokenAsync()).data);
  } catch {
    // Sans internet ni service de Google : réessayé à l'ouverture suivante.
    return null;
  }
}

export function surAdresse(f: (adresse: string) => void): () => void {
  if (!disponible) return () => {};
  const a = Notifications.addPushTokenListener((t) => f(String(t.data)));
  return () => a.remove();
}

function appui(r: Notifications.NotificationResponse): Appui | null {
  const { content, trigger } = r.notification.request;
  const distant = (trigger as { remoteMessage?: { data?: unknown; notification?: { body?: string } } } | null)?.remoteMessage;
  const alerte = alerteDe(content.data, distant?.data);
  return alerte ? { alerte, texte: content.body ?? distant?.notification?.body ?? '' } : null;
}

/** Les appuis, y compris celui qui a ouvert l'application. */
export function surAppui(f: (a: Appui) => void): () => void {
  if (!disponible) return () => {};
  const traiter = (r: Notifications.NotificationResponse | null) => {
    const a = r && appui(r);
    if (a) f(a);
  };
  const abonnement = Notifications.addNotificationResponseReceivedListener(traiter);
  traiter(Notifications.getLastNotificationResponse());
  Notifications.clearLastNotificationResponse();
  return () => abonnement.remove();
}

export function reglerLeCanal(canal: string): Promise<void> {
  return Linking.sendIntent('android.settings.CHANNEL_NOTIFICATION_SETTINGS', [
    { key: 'android.provider.extra.APP_PACKAGE', value: Constants.expoConfig?.android?.package ?? '' },
    { key: 'android.provider.extra.CHANNEL_ID', value: canal },
  ]);
}
