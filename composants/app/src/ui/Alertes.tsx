// Les alertes et leurs filtres : écran Alertes, ou onglet État sur téléphone (E06 AD-91).
import { useQuery } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';
import { useEffect, useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { filtrer, jourEtHeure, type Filtre } from '../domaine/affichage';
import type { AlerteAffichee } from '../domaine/alertes';
import type { Alerte } from '../domaine/types';
import { useMaison } from '../donnees/maison';
import { accents, c } from '../theme';
import { Icone, s, type NomIcone } from './base';
import { Rappels } from './Rappels';

const FILTRES: [Filtre, string][] = [['erreurs', 'Erreurs'], ['alertes', 'Alertes'], ['terminees', 'Terminées']];

function apparence(a: Alerte): { icone: NomIcone; couleur: string; fond: string; encre: string } {
  if (a.etat === 'resolue') return { icone: 'check-circle-outline', couleur: c.presents, fond: c.surface, encre: c.encre };
  if (a.gravite === 'alerte') return { icone: 'alert-outline', couleur: c.attention, fond: c.surface, encre: c.encre };
  return { icone: 'alert-octagon-outline', couleur: c.panneIcone, fond: c.panne, encre: c.panneEncre };
}

/** `appelee` et `texte` : alerte ouverte depuis une notification, mise en tête et en évidence.
 *  `precision` : ce que l'écran sait de plus sur une alerte. */
export function ListeAlertes({ appelee, texte, precision }: Readonly<{ appelee?: string; texte?: string; precision?: (a: Alerte) => string }>) {
  const m = useMaison();
  // Plusieurs filtres à la fois ; les terminées ne sont pas cochées au départ.
  const [coches, setCoches] = useState<Filtre[]>(['erreurs', 'alertes']);
  const cocher = (f: Filtre) => setCoches((avant) => (avant.includes(f) ? avant.filter((x) => x !== f) : [...avant, f]));
  // Les alertes terminées ne sont demandées que quand l'onglet est à l'écran.
  const visible = useIsFocused();
  const resolues = useQuery({ queryKey: ['resolues', m.voie], queryFn: m.lireResolues, enabled: m.actif && !m.injoignable && visible, refetchInterval: m.periode, retry: false });
  const alertes: AlerteAffichee[] = [...(m.maison?.alertes ?? []), ...(resolues.data ?? [])];
  const accent = accents[m.couleur];
  const trouvee = alertes.find((a) => a.id === appelee || (!!appelee && a.reunie === appelee));
  useEffect(() => {
    if (appelee) setCoches(['erreurs', 'alertes']);
  }, [appelee]);
  const autres = filtrer(alertes, coches).filter((a) => a !== trouvee);
  const visibles = trouvee ? [trouvee, ...autres] : autres;
  let annonce = '';
  if (appelee && m.injoignable && !trouvee) annonce = texte ? `Notification reçue : ${texte}` : '';
  else if (trouvee?.etat === 'resolue') annonce = 'Cette alerte est terminée.';
  else if (appelee && !trouvee && resolues.isSuccess && m.maison) annonce = 'Cette alerte n’est plus dans la liste.';

  return (
    <>
      <View style={[s.ligne, { gap: 6, flexWrap: 'nowrap' }]}>
        {FILTRES.map(([cle, nom]) => {
          const coche = coches.includes(cle);
          const encre = coche ? accent.encre : c.encre;
          const nombre = filtrer(alertes, [cle]).length;
          return (
            <Pressable key={cle} accessibilityRole="button" accessibilityLabel={`${nom}, ${nombre}`} accessibilityState={{ selected: coche }}
              aria-pressed={coche} onPress={() => cocher(cle)}
              style={{ flex: 1, minHeight: 56, justifyContent: 'center', alignItems: 'center', borderRadius: 14, backgroundColor: coche ? accent.fond : c.controle }}>
              <Text style={{ fontSize: 22, fontWeight: '700', color: encre }}>{nombre}</Text>
              <Text numberOfLines={1} style={{ fontSize: 12, color: encre }}>{nom.toLowerCase()}</Text>
            </Pressable>
          );
        })}
      </View>
      {!!annonce && <Text testID="annonce" style={[s.carte, s.texte]}>{annonce}</Text>}
      {visibles.length === 0 && <Text style={s.doux}>Rien à signaler.</Text>}
      {visibles.map((a) => {
        const v = apparence(a);
        return (
          <View key={a.id} testID={a === trouvee ? 'alerte-appelee' : 'alerte'}
            style={[s.carte, { backgroundColor: v.fond, opacity: a.etat === 'resolue' ? 0.55 : 1 },
              a === trouvee && { borderWidth: 2, borderColor: accent.fond }]}>
            <View style={[s.ligne, { flexWrap: 'nowrap' }]}>
              <Icone name={v.icone} size={22} color={v.couleur} />
              <Text style={[s.texte, { flex: 1, color: v.encre }]}>{a.message}</Text>
            </View>
            <Text style={[s.doux, { color: v.encre }]}>
              {a.etat === 'resolue' && a.resolueLe ? `Terminée le ${jourEtHeure(a.resolueLe)}` : `Depuis le ${jourEtHeure(a.depuis ?? a.ouverteLe)}`}
            </Text>
            {!!precision?.(a) && <Text style={[s.doux, { color: v.encre }]}>{precision(a)}</Text>}
            <Rappels alerte={a} />
          </View>
        );
      })}
    </>
  );
}
