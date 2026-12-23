import { useQuery } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';
import { useState } from 'react';
import { Pressable, ScrollView, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { filtrer, jourEtHeure, pluriel, type Filtre } from '../src/domaine/affichage';
import type { Alerte } from '../src/domaine/types';
import { useMaison } from '../src/donnees/maison';
import { accents, c } from '../src/theme';
import { Icone, s, type NomIcone } from '../src/ui/base';

const FILTRES: [Filtre, string][] = [['toutes', 'Toutes'], ['erreurs', 'Erreurs'], ['alertes', 'Alertes'], ['terminees', 'Terminées']];

function apparence(a: Alerte): { icone: NomIcone; couleur: string; fond: string; encre: string } {
  if (a.etat === 'resolue') return { icone: 'check-circle-outline', couleur: c.presents, fond: c.surface, encre: c.encre };
  if (a.gravite === 'alerte') return { icone: 'alert-outline', couleur: c.attention, fond: c.surface, encre: c.encre };
  return { icone: 'alert-octagon-outline', couleur: c.panneIcone, fond: c.panne, encre: c.panneEncre };
}

export default function EcranAlertes() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const [filtre, setFiltre] = useState<Filtre>('toutes');
  // Les alertes terminées ne sont demandées que quand l'onglet est à l'écran.
  const visible = useIsFocused();
  const resolues = useQuery({ queryKey: ['resolues'], queryFn: m.lireResolues, enabled: m.actif && visible, refetchInterval: 5000, retry: false });
  const alertes = [...(m.maison?.alertes ?? []), ...(resolues.data ?? [])];
  const enCours = m.maison?.alertes.length ?? 0;
  const accent = accents[m.couleur];
  const visibles = filtrer(alertes, filtre);

  return (
    <ScrollView style={{ marginTop: marge.top }} contentContainerStyle={s.ecran}>
      <Text style={s.titre}>{enCours === 0 ? 'Aucune alerte en cours' : `${pluriel(enCours, 'alerte')} en cours`}</Text>
      <View style={[s.ligne, { gap: 6, flexWrap: 'nowrap' }]}>
        {FILTRES.map(([cle, nom]) => (
          <Pressable key={cle} accessibilityRole="button" accessibilityState={{ selected: cle === filtre }} onPress={() => setFiltre(cle)}
            style={{ flexGrow: 1, flexShrink: 1, minHeight: 48, justifyContent: 'center', alignItems: 'center', paddingHorizontal: 6, borderRadius: 999, backgroundColor: cle === filtre ? accent.fond : c.controle }}>
            <Text numberOfLines={1} adjustsFontSizeToFit style={{ fontSize: 13, color: cle === filtre ? accent.encre : c.encre, fontWeight: '600' }}>{`${nom} ${filtrer(alertes, cle).length}`}</Text>
          </Pressable>
        ))}
      </View>
      {visibles.length === 0 && <Text style={s.doux}>Rien à signaler.</Text>}
      {visibles.map((a) => {
        const v = apparence(a);
        return (
          <View key={a.id} testID="alerte" style={[s.carte, { backgroundColor: v.fond, opacity: a.etat === 'resolue' ? 0.55 : 1 }]}>
            <View style={[s.ligne, { flexWrap: 'nowrap' }]}>
              <Icone name={v.icone} size={22} color={v.couleur} />
              <Text style={[s.texte, { flex: 1, color: v.encre }]}>{a.message}</Text>
            </View>
            <Text style={[s.doux, { color: v.encre }]}>
              {a.etat === 'resolue' && a.resolueLe ? `Terminée le ${jourEtHeure(a.resolueLe)}` : `Depuis le ${jourEtHeure(a.ouverteLe)}`}
            </Text>
          </View>
        );
      })}
    </ScrollView>
  );
}
