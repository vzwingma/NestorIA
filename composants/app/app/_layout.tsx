import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Tabs } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { View } from 'react-native';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { FournisseurMaison, useMaison } from '../src/donnees/maison';
import { FournisseurNotifications } from '../src/donnees/notifications';
import { suffit } from '../src/domaine/role';
import { accents, c } from '../src/theme';
import { Accent, Icone, type NomIcone } from '../src/ui/base';
import { Connexion } from '../src/ui/Connexion';
import { telephone } from '../src/ui/ecran';
import { LARGEUR_INVITE, useFenetre } from '../src/ui/fenetre';

// À la maison, le hub est sur le Wi-Fi : les lectures ne dépendent pas d'internet (E06 AD-7).
const client = new QueryClient({
  defaultOptions: { queries: { networkMode: 'always' }, mutations: { networkMode: 'always' } },
});

const ONGLETS: [string, string, NomIcone][] = [
  ['index', 'Maison', 'home-outline'],
  ['temperatures', 'Températures', 'thermometer'],
  ['scenarios', 'Scénarios', 'calendar-clock'],
  ['etat', 'État', 'pulse'],
  ['alertes', 'Alertes', 'bell-outline'],
  ['reglages', 'Réglages', 'cog-outline'],
];

// Les options des onglets ne sont définies qu'une fois, hors du rendu.
const onglets = ONGLETS.map(([nom, titre, icone]) => ({
  nom,
  options: {
    title: titre,
    tabBarIcon: ({ color, size }: { color: unknown; size: number }) => <Icone name={icone} color={String(color)} size={size} />,
  },
}));

/** En dessous de cette largeur par onglet, « Températures » serait coupé (E06 AD-57). */
const LARGEUR_ONGLET = 74;
const abreges = onglets.map((o) =>
  o.nom === 'temperatures' ? { ...o, options: { ...o.options, title: 'Temp.', tabBarAccessibilityLabel: 'Températures' } } : o,
);

function Ecrans() {
  const m = useMaison();
  const { width, fontScale } = useFenetre();
  // L'invité n'a ni alertes, ni état de la maison (E06 AD-64).
  // Sur téléphone, les alertes se lisent dans l'onglet État (E06 AD-91).
  let caches: string[] = telephone() ? ['alertes'] : [];
  if (!suffit(m.role, 'utilisateur')) caches = ['alertes', 'etat'];
  const visibles = onglets.length - caches.length;
  const serre = width / (visibles * fontScale) < LARGEUR_ONGLET;
  if (m.acces === 'chargement') return null;
  // Juste après un appairage, la proposition d'associer Google (E06-REQ-37).
  if (m.acces !== 'ok' || m.proposerGoogle) return <Connexion />;
  return (
    <View testID="ecrans" style={[{ flex: 1 }, m.role === 'invite' && { width: '100%', maxWidth: LARGEUR_INVITE, alignSelf: 'center' }]}>
      <Tabs
        screenOptions={{
          headerShown: false,
          tabBarActiveTintColor: accents[m.couleur].fond,
          tabBarInactiveTintColor: c.encreDouce,
          tabBarStyle: { backgroundColor: c.bandeau, borderTopColor: c.trait },
          sceneStyle: { backgroundColor: c.fond },
        }}
      >
        {(serre ? abreges : onglets).map((o) => (
          <Tabs.Screen key={o.nom} name={o.nom} options={caches.includes(o.nom) ? { ...o.options, href: null } : o.options} />
        ))}
        <Tabs.Screen name="connexion" options={{ href: null }} />
        <Tabs.Screen name="invitation" options={{ href: null }} />
      </Tabs>
    </View>
  );
}

function Cadre() {
  const { geste, couleur } = useMaison();
  return (
    <View style={{ flex: 1, backgroundColor: c.fond }} onTouchStart={geste} onPointerDown={geste}>
      <StatusBar style="light" />
      <Accent.Provider value={accents[couleur]}>
        <Ecrans />
      </Accent.Provider>
    </View>
  );
}

export default function Racine() {
  return (
    <SafeAreaProvider>
      <QueryClientProvider client={client}>
        <FournisseurMaison>
          <FournisseurNotifications>
            <Cadre />
          </FournisseurNotifications>
        </FournisseurMaison>
      </QueryClientProvider>
    </SafeAreaProvider>
  );
}
