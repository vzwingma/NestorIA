import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Tabs } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { View } from 'react-native';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { FournisseurMaison, useMaison } from '../src/donnees/maison';
import { accents, c } from '../src/theme';
import { Icone, type NomIcone } from '../src/ui/base';
import { Connexion } from '../src/ui/Connexion';

// Le hub est sur le Wi-Fi : les lectures ne dépendent pas d'internet (E06 AD-7).
const client = new QueryClient({
  defaultOptions: { queries: { networkMode: 'always' }, mutations: { networkMode: 'always' } },
});

const ONGLETS: [string, string, NomIcone][] = [
  ['index', 'Maison', 'home-outline'],
  ['alertes', 'Alertes', 'bell-outline'],
  ['reglages', 'Réglages', 'cog-outline'],
];

function Ecrans() {
  const m = useMaison();
  if (m.acces === 'chargement') return null;
  if (m.acces !== 'ok') return <Connexion />;
  return (
    <Tabs
      screenOptions={{
        headerShown: false,
        tabBarActiveTintColor: accents[m.couleur].fond,
        tabBarInactiveTintColor: c.encreDouce,
        tabBarStyle: { backgroundColor: c.bandeau, borderTopColor: c.trait },
        sceneStyle: { backgroundColor: c.fond },
      }}
    >
      {ONGLETS.map(([nom, titre, icone]) => (
        <Tabs.Screen key={nom} name={nom}
          options={{ title: titre, tabBarIcon: ({ color, size }) => <Icone name={icone} color={String(color)} size={size} /> }} />
      ))}
    </Tabs>
  );
}

export default function Racine() {
  return (
    <SafeAreaProvider>
      <QueryClientProvider client={client}>
        <FournisseurMaison>
          <View style={{ flex: 1, backgroundColor: c.fond }}>
            <StatusBar style="light" />
            <Ecrans />
          </View>
        </FournisseurMaison>
      </QueryClientProvider>
    </SafeAreaProvider>
  );
}
