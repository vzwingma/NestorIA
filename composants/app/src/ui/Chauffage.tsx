// Le panneau du thermostat (E06 AD-51 à AD-55).
import { useQuery } from '@tanstack/react-query';
import { useFocusEffect } from 'expo-router';
import { useCallback, useEffect, useRef, useState } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import { borner, cadran, degres, mesureDouteuse, phraseReglage, prochainReglage, sansSuite, type Suivie } from '../domaine/chauffage';
import { Envoi } from '../domaine/envoi';
import type { Equipement } from '../domaine/types';
import { useMaison } from '../donnees/maison';
import { accents, c } from '../theme';
import { Bouton, s } from './base';
import { Cadran } from './Cadran';
import { Douteuse } from './Mesure';

export function Chauffage({ thermostat: e }: Readonly<{ thermostat: Equipement }>) {
  const m = useMaison();
  const accent = accents[m.couleur].fond;
  const limites = e.limites?.consigne;
  const injoignable = e.disponibilite === 'injoignable';
  const [choisie, setChoisie] = useState<number | null>(null);
  const [echec, setEchec] = useState<number | null>(null);
  const [visible, setVisible] = useState(false);

  const commander = useRef(m.commander);
  // Application quittée : la valeur en attente part par le chemin déjà choisi.
  if (m.actif) commander.current = m.commander;
  const thermostat = useRef(e);
  thermostat.current = e;
  const [envoi] = useState(
    () => new Envoi((v) => commander.current(thermostat.current, 'consigne', v), setChoisie),
  );

  // Changer d'onglet ou quitter l'application envoie la valeur affichée.
  useFocusEffect(
    useCallback(() => {
      setVisible(true);
      return () => {
        setVisible(false);
        setEchec(null);
        envoi.vider();
      };
    }, [envoi]),
  );
  useEffect(() => {
    if (!m.actif) envoi.vider();
  }, [m.actif, envoi]);

  // Demande disparue sans que la consigne ait suivi (AD-53) ; onglet ou
  // application quittés, on ne suit plus rien.
  const suivie = useRef<Suivie>(null);
  useEffect(() => {
    if (!visible || !m.actif) {
      suivie.current = null;
      return;
    }
    const perdue = sansSuite(suivie.current, e);
    if (perdue !== null) setEchec(perdue);
    if (e.demande) setEchec(null);
    suivie.current = e.demande ?? null;
  }, [e, visible, m.actif]);

  const scenarios = useQuery({
    queryKey: ['scenarios', m.voie],
    queryFn: m.lireScenarios,
    enabled: visible && m.actif && !m.injoignable && !!limites,
    retry: false,
    refetchInterval: 60_000,
  });

  const vu = cadran(e, choisie, echec);
  const reglable = !!limites && !injoignable && !m.injoignable;
  const choisir = (v: number, toutDeSuite: boolean) => {
    setEchec(null);
    envoi.choisir(v, toutDeSuite);
  };
  const horsGel = !!limites && vu.valeur === limites.horsGel;
  // « Actif » seulement quand le thermostat l'a confirmé (AD-53).
  const horsGelActif = horsGel && vu.titre === 'Consigne';
  const prochain = prochainReglage(scenarios.isError ? [] : (scenarios.data?.scenarios ?? []), e.id);
  const mesure = e.etat.temperature;
  let phrase = vu.phrase;
  if (injoignable) phrase = 'Injoignable';

  return (
    <View testID="chauffage" style={st.panneau}>
      <Text style={s.section}>{e.nom}</Text>
      {e.etat.regime === 'arret' && (
        <Text style={[s.texte, st.arret]}>Chauffage arrêté depuis l'application Tydom. Une consigne peut rester sans effet.</Text>
      )}
      <Cadran
        titre={vu.titre}
        valeur={vu.valeur}
        limites={limites}
        accent={accent}
        grise={injoignable}
        bloque={m.injoignable}
        annuler={() => envoi.annuler()}
        viser={(v) => {
          setEchec(null);
          envoi.viser(v);
        }}
        // Le curseur remis sur la valeur en place n'envoie rien de différent.
        choisir={(v) => choisir(v, true)}
        changer={(sens) => {
          if (reglable && vu.valeur !== undefined) choisir(borner(vu.valeur + sens * limites.pas, limites), false);
        }}
      />
      {mesure !== undefined && (
        <View accessible style={st.centre}>
          <Text style={s.doux}>Mesure du thermostat</Text>
          <Douteuse si={!!m.maison && mesureDouteuse(e.id, m.maison)}>
            <Text style={[s.texte, st.mesure]}>{degres(mesure)}</Text>
          </Douteuse>
        </View>
      )}
      {!!phrase && <Text testID="etat-consigne" accessibilityLiveRegion="polite" style={[s.texte, st.phrase]}>{phrase}</Text>}
      {!!prochain && <Text testID="reglage-automatique" style={[s.doux, st.phrase]}>{phraseReglage(prochain)}</Text>}
      {!!prochain && horsGel && prochain.valeur > limites.horsGel && (
        <Text style={[s.doux, st.phrase]}>Pour garder le hors gel en votre absence, passez la maison en Vacances.</Text>
      )}
      {!!limites && (
        <Bouton
          titre={horsGelActif ? 'Hors gel actif' : `Hors gel, ${degres(limites.horsGel)}`}
          desactive={horsGel || !reglable}
          onPress={() => choisir(limites.horsGel, true)}
        />
      )}
    </View>
  );
}

const st = StyleSheet.create({
  panneau: { backgroundColor: c.bandeau, borderWidth: 1, borderColor: c.controle, borderRadius: 20, padding: 16, gap: 12 },
  arret: { backgroundColor: c.surface, borderLeftWidth: 4, borderLeftColor: c.attention, borderRadius: 10, padding: 10 },
  centre: { alignItems: 'center' },
  mesure: { fontSize: 24, fontWeight: '700' },
  phrase: { textAlign: 'center' },
});
