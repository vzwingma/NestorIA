// Technique et marque de chaque composant de la vue « Technique » (E06 AD-24).
// La couleur dit de quoi il s'agit, jamais l'état : jaune et vert d'état exclus.
import type { ComponentProps } from 'react';
import type { ImageSourcePropType } from 'react-native';
import { c } from '../theme';
import type { Icone } from './base';

export interface Marque {
  icone: ComponentProps<typeof Icone>['name'];
  /** Icône prise dans les logos de FontAwesome : ici, la framboise. */
  logo?: boolean;
  /** Logo fourni par VinZ & Caro : remplit la pastille, à la place de l'icône. */
  image?: ImageSourcePropType;
  couleur: string;
  /** Ce qui fait tourner le composant ; absent pour une clé inconnue. */
  technique?: string;
}

const MARQUES: Record<string, Marque> = {
  acces_distant: { icone: 'aws', couleur: '#FF9900', technique: 'AWS IoT Core' },
  api_distante: { icone: 'aws', couleur: '#FF9900', technique: 'AWS Lambda' },
  comptes_distants: { icone: 'aws', couleur: '#FF9900', technique: 'AWS Cognito' },
  freebox: { icone: 'router-wireless', image: require('../../assets/marques/free.png'), couleur: '#FF5F5F', technique: 'Box internet et Wi-Fi' },
  nas: { icone: 'nas', image: require('../../assets/marques/asustor.png'), couleur: '#63B3D4', technique: 'Asustor' },
  raspberry_pi: { icone: 'raspberry-pi', logo: true, couleur: '#F0628F', technique: 'Modèle 3' },
  hub: { icone: 'docker', couleur: '#4DB1F5', technique: 'Docker, en Go' },
  mosquitto: { icone: 'access-point-network', couleur: '#B79CF2', technique: 'Broker MQTT' },
  zigbee2mqtt: { icone: 'zigbee', couleur: '#FF8A65', technique: 'Clé ConBee III' },
  deconz: { icone: 'zigbee', couleur: '#FF8A65', technique: 'Clé ConBee III' },
  tydom: { icone: 'window-shutter', image: require('../../assets/marques/delta-dore.png'), couleur: '#2CC5A2', technique: 'Box Delta Dore' },
  linky: { icone: 'meter-electric', image: require('../../assets/marques/linky.png'), couleur: '#7EC8E3', technique: 'Compteur Enedis' },
  notifications: { icone: 'firebase', couleur: '#FF9F45', technique: 'Firebase' },
  historique: { icone: 'leaf', image: require('../../assets/marques/mongodb.png'), couleur: '#00ED64', technique: 'MongoDB Atlas' },
};

const INCONNUE: Marque = { icone: 'puzzle-outline', couleur: c.neutre };

export const marqueDe = (cle: string): Marque => MARQUES[cle] ?? INCONNUE;
