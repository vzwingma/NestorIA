// Onglet Scénarios : une colonne par phase sur grand écran, l'une sous l'autre
// sur un téléphone (E06 AD-32).
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';
import { useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { heure, nomPhase, pluriel, statut } from '../src/domaine/affichage';
import { PHRASES_CAUSE } from '../src/domaine/refus';
import { suffit } from '../src/domaine/role';
import {
  actionDetail, autres, conditions, delai, dernier, etatDe, heureDe, lignesCarte, phasesProches, placeDe, PHASES, prochain, quand, quandCourt, titreSansHeure,
  type Etat, type LigneCarte, type Noms, type Phase, type Place, type Scenario,
} from '../src/domaine/scenarios';
import { useMaison } from '../src/donnees/maison';
import { c, phases as couleurs } from '../src/theme';
import { Bouton, Feuille, Icone, relief, s, type NomIcone } from '../src/ui/base';
import { ecranLarge } from '../src/ui/ecran';
import { useFenetre } from '../src/ui/fenetre';

const SUSPENDUS = 'Le hub ne connaît pas encore l’heure : les horaires sont suspendus.';
// Les phases autres que l'actuelle sont estompées, sauf un échec. Sans ombre :
// Android la montrerait à travers la carte.
const ESTOMPE = { opacity: 0.4, elevation: 0 };

const ICONES: Record<Etat['genre'], [NomIcone, string]> = {
  desactive: ['pause-circle-outline', c.attention],
  prevu: ['clock-outline', c.aVenir],
  fait: ['check-circle-outline', c.presents],
  ecarte: ['minus-circle-outline', c.neutre],
  echec: ['alert-octagon-outline', c.panneIcone],
  aucun: ['clock-outline', c.neutre],
};

const st = StyleSheet.create({
  bandeau: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 8, paddingHorizontal: 16, paddingVertical: 12 },
  colonnes: { flexDirection: 'row', gap: 8, alignItems: 'stretch' },
  colonne: { borderWidth: 1, borderColor: c.trait, borderRadius: 14, overflow: 'hidden' },
  large: { flex: 1 },
  actuelle: { borderWidth: 2, borderColor: c.blanc },
  entete: { flexDirection: 'row', alignItems: 'center', gap: 6, paddingHorizontal: 10, paddingVertical: 8 },
  cartes: { padding: 8, gap: 8 },
  // « Quand quelque chose change » suit la grille des cinq colonnes : une carte y a la même
  // largeur que dans sa phase (écart de 8 entre colonnes, puis 1 de bordure et 8 de marge).
  changements: { flexDirection: 'row', flexWrap: 'wrap', rowGap: 8, marginHorizontal: -4 },
  changement: { width: '20%', paddingHorizontal: 13 },
  carte: { borderRadius: 12, padding: 10, gap: 2, backgroundColor: c.surface },
  desactivee: { backgroundColor: 'transparent', borderStyle: 'dashed', elevation: 0 },
  enCours: { backgroundColor: c.blanc, borderRadius: 999, paddingHorizontal: 8 },
  ligne: { flexDirection: 'row', gap: 12 },
  horaire: { flexDirection: 'row', alignItems: 'baseline', justifyContent: 'space-between', flexWrap: 'wrap', gap: 6 },
  nom: { marginTop: 8, paddingTop: 8, borderTopWidth: 1, borderTopColor: c.trait, fontWeight: '700' },
  actions: { marginTop: 6, gap: 3 },
  puceListe: { flexDirection: 'row', gap: 6 },
  note: { fontStyle: 'italic' },
  autres: { flexDirection: 'row', gap: 6, marginTop: 8 },
  autresTexte: { flex: 1, fontSize: 13, fontStyle: 'italic' },
  pastille: { flexDirection: 'row', alignSelf: 'flex-start', alignItems: 'center', gap: 4, marginTop: 10, paddingHorizontal: 8, paddingVertical: 3, borderRadius: 999, borderWidth: 1 },
  pastilleTexte: { fontSize: 13, fontWeight: '700', flexShrink: 1 },
  libelle: { width: 90 },
});

function Carte({ scenario, place, etat, noms, lignes, maintenant, estompee, ouvrir }: Readonly<{
  scenario: Scenario; place: Place; etat: Etat; noms: Noms; lignes: LigneCarte[]; maintenant: Date; estompee: boolean; ouvrir: () => void;
}>) {
  const echec = etat.genre === 'echec';
  const eteinte = estompee && !echec;
  const encre = echec ? c.panneEncre : c.encre;
  // En estompé, le texte secondaire reprend la couleur principale.
  const douce = eteinte || echec ? encre : c.encreDouce;
  const titre = place.heure ?? titreSansHeure(scenario, noms);
  const [icone, couleur] = ICONES[etat.genre];
  const aussi = autres(scenario, noms);
  const attente = delai(scenario, etat, maintenant);
  return (
    <Pressable
      testID="scenario"
      accessibilityRole="button"
      accessibilityLabel={[titre || 'Sans heure', scenario.nom, ...lignes.map((l) => l.texte), etat.texte, attente].filter(Boolean).join(', ')}
      onPress={ouvrir}
      style={[st.carte, relief, echec && { backgroundColor: c.panne, borderColor: c.panneTrait },
        etat.genre === 'desactive' && st.desactivee, eteinte && ESTOMPE]}
    >
      <View style={st.horaire}>
        {!!titre && <Text style={[s.section, { color: encre }]}>{titre}</Text>}
        {!!attente && <Text style={[s.doux, { color: douce, fontSize: 13 }]}>{attente}</Text>}
      </View>
      <Text style={[s.texte, st.nom, { color: encre }]}>{scenario.nom}</Text>
      <View style={st.actions}>
        {lignes.map((l) => {
          const teinte = l.genre === 'echec' ? c.panneIcone : douce;
          return (
            <View key={`${l.genre}-${l.texte}`} style={st.puceListe}>
              {l.genre !== 'note' && <Text style={[s.doux, { color: teinte }]}>{l.genre === 'echec' ? '✕' : '•'}</Text>}
              <Text style={[s.doux, { color: teinte, flex: 1 }, l.genre === 'note' && st.note]}>{l.texte}</Text>
            </View>
          );
        })}
      </View>
      {!!aussi && (
        <View style={st.autres}>
          <Icone name="home-import-outline" size={16} color={douce} />
          <Text style={[s.doux, st.autresTexte, { color: douce }]}>{aussi}</Text>
        </View>
      )}
      <View style={[st.pastille, { borderColor: couleur, backgroundColor: `${couleur}26` }]}>
        <Icone name={icone} size={14} color={couleur} />
        <Text style={[st.pastilleTexte, { color: couleur }]}>{etat.texte}</Text>
      </View>
    </Pressable>
  );
}

function Ligne({ libelle, lignes }: Readonly<{ libelle: string; lignes: string[] }>) {
  if (!lignes.some(Boolean)) return null;
  return (
    <View style={st.ligne}>
      <Text style={[s.doux, st.libelle]}>{libelle}</Text>
      <View style={{ flex: 1 }}>
        {lignes.map((t) => <Text key={t} style={s.texte}>{t}</Text>)}
      </View>
    </View>
  );
}

export default function EcranScenarios() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const visible = useIsFocused();
  const [ouvert, setOuvert] = useState('');
  // Le bouton reste bloqué jusqu'à ce que l'état ait été relu.
  const [envoi, setEnvoi] = useState(false);
  const fenetre = useFenetre();
  const large = ecranLarge(fenetre);
  const lu = (cle: 'presence' | 'mode' | 'ete') => String(statut(m.maison?.statuts ?? [], cle)?.valeur ?? '');
  const moment = { presence: lu('presence'), mode: lu('mode'), ete: lu('ete') };
  const lecture = useQuery({
    // Les ordres prévus suivent la présence, le mode et l'Été : ils se relisent avec eux.
    queryKey: ['scenarios', m.voie, moment.presence, moment.mode, moment.ete],
    queryFn: m.lireScenarios,
    enabled: m.actif && !m.injoignable && !!m.voie && m.voie !== 'aucune' && visible,
    refetchInterval: m.periodeScenarios,
    placeholderData: keepPreviousData,
    retry: false,
  });

  const maintenant = new Date();
  const noms: Noms = new Map([...(m.maison?.equipements ?? []), ...(m.maison?.groupes ?? [])].map((x) => [x.id, x.nom]));
  const actuelle = String(statut(m.maison?.statuts ?? [], 'phase')?.valeur ?? 'inconnue');
  const bandeau = couleurs[actuelle] ?? couleurs.inconnue;
  const scenarios = lecture.data?.scenarios ?? [];
  const cycle: Phase[] = lecture.data?.phases ?? [];
  const desactives = scenarios.filter((x) => x.etat === 'inactif').length;
  const places = scenarios
    .map((scenario) => ({ scenario, place: placeDe(scenario, cycle), etat: etatDe(scenario, cycle, maintenant) }))
    .sort((a, b) => a.place.rang - b.place.rang);
  const phaseConnue = PHASES.includes(actuelle);
  const carte = (x: (typeof places)[number], estompee = false) => (
    <Carte key={x.scenario.id} {...x} noms={noms} lignes={lignesCarte(x.scenario, x.etat, noms, moment)} maintenant={maintenant} estompee={estompee} ouvrir={() => setOuvert(x.scenario.id)} />
  );
  const choisi = scenarios.find((x) => x.id === ouvert);
  const attente = envoi || (!!choisi && m.attente.has(choisi.id));
  const choisir = async (id: string, valeur: 'actif' | 'inactif') => {
    setEnvoi(true);
    await m.choisirEtat(id, valeur);
    setEnvoi(false);
  };
  // L'invité lit seulement, la phase en cours et la suivante (E06 AD-64).
  const modifiable = suffit(m.role, 'utilisateur');
  const inactif = choisi?.etat === 'inactif';
  const sinon = places.filter((x) => !x.place.phase);

  return (
    <View style={{ flex: 1 }}>
      <View style={{ height: marge.top, backgroundColor: bandeau.fond }} />
      <View testID="bandeau-scenarios" style={[st.bandeau, { backgroundColor: bandeau.fond }]}>
        <View>
          <Text style={[s.titre, { color: bandeau.encre }]}>Scénarios</Text>
          <Text style={[s.texte, { color: bandeau.encre }]}>{prochain(scenarios, maintenant)}</Text>
        </View>
        {desactives > 0 && (
          <Text style={[s.texte, { color: bandeau.encre }]}>{`${pluriel(desactives, 'scénario')} désactivé${desactives > 1 ? 's' : ''}`}</Text>
        )}
      </View>
      <ScrollView contentContainerStyle={s.ecran}>
        {m.injoignable && (
          <View style={[s.carte, { backgroundColor: c.panne }]}>
            <Text style={[s.texte, { color: c.panneEncre }]}>
              {[
                'La maison ne répond pas.',
                m.cause && PHRASES_CAUSE[m.cause],
                m.maison && `Dernier état connu à ${heure(m.maison.luLe)}.`,
              ].filter(Boolean).join(' ')}
            </Text>
            {m.cause === 'google_requis' && <Bouton titre="Se connecter avec Google" onPress={() => void m.connecterGoogle()} />}
            <Bouton titre="Réessayer maintenant" onPress={m.relire} />
          </View>
        )}
        {lecture.isError && !m.injoignable && <Text style={s.doux}>Les scénarios n’ont pas pu être relus.</Text>}
        {!lecture.data && !lecture.isError && !m.injoignable && <Text style={s.doux}>Lecture des scénarios…</Text>}
        <View style={{ gap: 14, opacity: m.injoignable ? 0.55 : 1 }}>
          {lecture.data && !cycle.length && (
            <>
              <Text style={s.texte}>{SUSPENDUS}</Text>
              <View testID="liste" style={{ gap: 8 }}>{places.map((x) => carte(x))}</View>
            </>
          )}
          {cycle.length > 0 && (
            <View style={large ? st.colonnes : { gap: 8 }}>
              {(modifiable ? PHASES : phasesProches(actuelle, cycle)).map((valeur) => {
                const ici = places.filter((x) => x.place.phase === valeur);
                const debut = cycle.find((p) => p.valeur === valeur)?.debut;
                const couleur = couleurs[valeur];
                const enCours = valeur === actuelle;
                const estompee = phaseConnue && !enCours;
                return (
                  <View key={valeur} testID={`phase-${valeur}`} style={[st.colonne, large && st.large, enCours && st.actuelle]}>
                    <View style={[st.entete, { backgroundColor: couleur.fond }, estompee && ESTOMPE]}>
                      <Text style={[s.texte, { color: couleur.encre, fontWeight: '700' }]}>{nomPhase(valeur)}</Text>
                      {enCours && <View style={st.enCours}><Text style={{ color: c.fond, fontSize: 12 }}>en cours</Text></View>}
                      <Text style={[s.doux, { color: couleur.encre, marginLeft: 'auto' }]}>{debut ? heureDe(debut) : ''}</Text>
                    </View>
                    <View style={st.cartes}>
                      {ici.map((x) => carte(x, estompee))}
                      {!ici.length && <Text style={[s.doux, estompee && ESTOMPE]}>Rien de prévu</Text>}
                    </View>
                  </View>
                );
              })}
            </View>
          )}
          {cycle.length > 0 && sinon.length > 0 && (
            <View testID="changements" style={{ gap: 8 }}>
              <Text style={s.section}>Quand quelque chose change</Text>
              <View style={large ? st.changements : { gap: 8 }}>{sinon.map((x) => <View key={x.scenario.id} style={large && st.changement}>{carte(x)}</View>)}</View>
            </View>
          )}
        </View>
      </ScrollView>

      {!!m.message && (
        <View accessibilityLiveRegion="polite" style={[s.carte, { position: 'absolute', left: 16, right: 16, bottom: 16, backgroundColor: c.controle }]}>
          <Text testID="message" style={s.texte}>{m.message}</Text>
        </View>
      )}

      {choisi && (
        <Feuille titre={choisi.nom} fermer={() => setOuvert('')}>
          <ScrollView testID="detail" style={{ maxHeight: fenetre.height * 0.7 }} contentContainerStyle={{ gap: 10 }}>
            <Ligne libelle="Quand" lignes={[quand(choisi, noms)]} />
            <Ligne libelle="Si" lignes={[conditions(choisi)]} />
            <Ligne libelle="Action" lignes={choisi.actions.flatMap((a) => actionDetail(a, noms))} />
            <Ligne libelle="Dernier" lignes={choisi.derniere ? [dernier(choisi.derniere, maintenant)] : []} />
            <Ligne libelle="Prochain" lignes={choisi.prochaine ? [quandCourt(choisi.prochaine.prevueLe, maintenant)] : []} />
            {modifiable && !inactif && <Text style={s.doux}>Désactivé, il ne part plus jusqu’à ce que vous le réactiviez. Rien ne bouge tout de suite.</Text>}
            {!!m.message && <Text style={[s.texte, { color: c.attention }]}>{m.message}</Text>}
            {attente && <ActivityIndicator color={c.encre} />}
            {modifiable && (
              <Bouton
                titre={inactif ? 'Réactiver' : 'Désactiver'}
                danger={!inactif}
                desactive={attente || m.injoignable}
                onPress={() => void choisir(choisi.id, inactif ? 'actif' : 'inactif')}
              />
            )}
          </ScrollView>
        </Feuille>
      )}
    </View>
  );
}
