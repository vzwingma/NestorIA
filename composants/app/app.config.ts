import { existsSync } from 'node:fs';
import type { ExpoConfig } from 'expo/config';
import { version } from './package.json';

// Projet Firebase (E06 AD-47) : sans ce fichier, l'APK se construit sans
// notifications. Il n'est pas versionné : le dépôt est public.
const firebase = process.env.GOOGLE_SERVICES_JSON;
const notifications = !!firebase && existsSync(firebase);

const config: ExpoConfig = {
  name: 'NestorIA',
  // Celui du projet Expo (VinZ & Caro) : EAS refuse une autre valeur.
  slug: 'nestorai',
  scheme: 'nestor-ia',
  // « X.Y.0-dev » entre deux versions (.github/scripts/version-courante.sh).
  version: process.env.NESTOR_IA_VERSION || version,
  orientation: 'portrait',
  backgroundColor: '#0B1326',
  icon: './assets/icone-jaune.png',
  platforms: ['android', 'web'],
  android: {
    // Ne change plus : différent de l'application actuelle (E06 AD-9).
    package: 'io.github.vzwingma.nestor.ia',
    // Croît à chaque construction, pour que l'APK remplace le précédent.
    versionCode: Number(process.env.NESTOR_IA_VERSION_CODE ?? 1),
    // Ni jeton ni dernier état dans la sauvegarde Android.
    allowBackup: false,
    adaptiveIcon: { foregroundImage: './assets/icone-jaune.png', backgroundColor: '#172430' },
    permissions: ['android.permission.ACCESS_LOCAL_NETWORK'],
    ...(notifications ? { googleServicesFile: firebase } : {}),
    blockedPermissions: ['android.permission.RECORD_AUDIO'],
  },
  web: { bundler: 'metro', output: 'single', favicon: './assets/portrait-jaune.png' },
  // Projet Expo (EAS), renseigné par le workflow Release.
  extra: { notifications, ...(process.env.EAS_PROJECT_ID ? { eas: { projectId: process.env.EAS_PROJECT_ID } } : {}) },
  plugins: [
    'expo-router',
    'expo-secure-store',
    ['expo-camera', { recordAudioAndroid: false }],
    ['expo-alternate-app-icons', [{ name: 'Bleu', android: { foregroundImage: './assets/icone-bleu.png', backgroundColor: '#172130' } }]],
    ['expo-notifications', { icon: './assets/notification.png', color: '#172430' }],
    './plugins/reseau-hub.js',
  ],
};

export default config;
