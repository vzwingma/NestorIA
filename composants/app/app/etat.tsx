// Onglet État : où est le problème et ce qui marche encore. Les vues
// techniques sont pour la tablette et l'ordinateur (E06 AD-21, AD-26). Aucune
// commande de la maison ici, sauf « Laisser ouvert » sur téléphone (AD-91).
import { useQuery } from '@tanstack/react-query';
import { Redirect, router, useIsFocused, useLocalSearchParams, useNavigation } from 'expo-router';
import { useEffect, useState } from 'react';
import { Pressable, RefreshControl, ScrollView, StyleSheet, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { heure, jourEtHeure, versionLisible } from '../src/domaine/affichage';
import { bilanAvecAlertes, detailPasserelle, etatMaison, etatPiece, etatPlayer, lignesDePiece, texteBilan } from '../src/domaine/etat';
import { suffit } from '../src/domaine/role';
import { etatTechnique } from '../src/domaine/technique';
import type { Alerte, Equipement, Piece } from '../src/domaine/types';
import { useMaison } from '../src/donnees/maison';
import { useTechnique } from '../src/donnees/technique';
import { accents, c } from '../src/theme';
import { ListeAlertes } from '../src/ui/Alertes';
import { Icone, relief, s, vise, type NomIcone } from '../src/ui/base';
import { Configuration } from '../src/ui/Configuration';
import { ecranLarge, telephone } from '../src/ui/ecran';
import { useFenetre } from '../src/ui/fenetre';
import { APPARENCE, Ligne, st as cadre } from '../src/ui/Etat';
import { PanneauInjoignable, Voile } from '../src/ui/Injoignable';
import { Disposition } from '../src/ui/Plan';
import { Annonce } from '../src/ui/Surcouches';
import { Historique, useConsultable } from '../src/ui/Historique';
import { Technique } from '../src/ui/Technique';
import { Zigbee } from '../src/ui/Zigbee';

type Vue = 'maison' | 'technique' | 'zigbee' | 'configuration';
/** Un relevé du maillage est attendu 3 minutes au plus (AD-25). */
const ATTENTE_RELEVE = 180_000;

const ICONES: Record<Equipement['type'], NomIcone> = {
  lumiere: 'lightbulb-outline',
  lumiere_switch: 'power-socket-fr',
  prise: 'power-socket-fr',
  capteur_climat: 'thermometer',
  capteur_ouverture: 'window-closed-variant',
  bouton: 'gesture-tap-button',
  volet: 'window-shutter',
  thermostat: 'radiator',
};

/** Un invité n'a pas l'état de la maison : l'écran ramène à la maison (E06 AD-64). */
export default function EcranEtat() {
  const { role } = useMaison();
  if (role === 'invite') return <Redirect href="/" />;
  return suffit(role, 'utilisateur') ? <VuesDeLEtat /> : null;
}

function VuesDeLEtat() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const fenetre = useFenetre();
  const [choisie, setChoisie] = useState('');
  // Les mesures ne sont demandées que quand l'onglet est à l'écran (AD-27). Une
  // seule clé pour les deux voies : maison injoignable, les dernières restent.
  const visible = useIsFocused();
  const lisible = m.actif && !m.injoignable && visible && !!m.maison;
  const [vueChoisie, setVueChoisie] = useState<Vue>('maison');
  // Réglages renvoie ici vers la configuration du hub.
  const [depuisReglages, setDepuisReglages] = useState(false);
  // Les graphes ouverts depuis une fiche de la vue Technique.
  const [graphesDe, setGraphesDe] = useState<'pi' | 'electricite' | null>(null);
  const consultable = useConsultable();
  // Au retour des graphes du Pi, sa fiche reste ouverte (E06-REQ-118).
  const [ficheOuverte, setFicheOuverte] = useState('');
  const { vue: demandee, alerte: appelee, texte } = useLocalSearchParams<{ vue?: string; alerte?: string; texte?: string }>();
  // Sur téléphone, les alertes sont ici (AD-91) ; celle d'une notification
  // reste en évidence jusqu'à ce qu'on quitte l'onglet.
  const avecAlertes = telephone();
  const navigation = useNavigation();
  useEffect(() => navigation.addListener('blur', () => navigation.setParams({ alerte: undefined, texte: undefined } as never)), [navigation]);
  useEffect(() => {
    if (demandee !== 'configuration') return;
    setVueChoisie('configuration');
    setDepuisReglages(true);
    router.setParams({ vue: undefined });
  }, [demandee]);
  const ouvrirConfiguration = () => {
    setDepuisReglages(false);
    setVueChoisie('configuration');
  };
  const quitterConfiguration = () => {
    setVueChoisie(depuisReglages ? 'maison' : 'technique');
    if (depuisReglages) router.navigate('/reglages');
  };
  const technique = useTechnique();
  // Une vue qui cesse d'être proposée ramène à la maison (AD-21).
  const vue: Vue = technique ? vueChoisie : 'maison';
  // Une autre vue oublie la fiche à rouvrir.
  useEffect(() => {
    if (vue !== 'technique') setFicheOuverte('');
  }, [vue]);
  useEffect(() => {
    if (!technique) setVueChoisie('maison');
  }, [technique]);
  const mesures = useQuery({
    queryKey: ['mesures'], queryFn: m.lireMesures, enabled: lisible && (vue === 'maison' || vue === 'technique' || vue === 'zigbee'),
    refetchInterval: () => Math.max(30_000, m.periode()), retry: false,
  });

  // Relevé demandé : la carte est relue toutes les 5 s, jusqu'à une nouvelle heure.
  const [releve, setReleve] = useState<{ avant: string; fin: number } | null>(null);
  const [refus, setRefus] = useState('');
  const carte = useQuery({
    queryKey: ['zigbee'], queryFn: m.lireCarte, enabled: lisible && vue === 'zigbee',
    refetchInterval: releve ? 5000 : 30_000, retry: false,
  });
  const releveLe = carte.data?.maillage?.releveLe ?? '';
  useEffect(() => {
    if (!releve) return;
    if (releveLe !== releve.avant) {
      setReleve(null);
      setRefus('');
      return;
    }
    const t = setTimeout(() => {
      setReleve(null);
      setRefus("Le relevé n'est pas arrivé.");
    }, Math.max(0, releve.fin - Date.now()));
    return () => clearTimeout(t);
  }, [releve, releveLe]);
  const relever = async () => {
    setRefus('');
    const statut = await m.demanderMaillage();
    if (statut === 409) setRefus('Un relevé est déjà en cours.');
    else if (statut !== 202) setRefus("Le relevé n'a pas pu être demandé.");
    if (statut === 202 || statut === 409) setReleve({ avant: releveLe, fin: Date.now() + ATTENTE_RELEVE });
  };
  const configuration = useQuery({
    queryKey: ['configuration'], queryFn: m.lireConfiguration, enabled: lisible && vue === 'configuration',
    gcTime: 0, retry: false, // relue à chaque ouverture (AD-27)
  });

  const maison = m.maison;
  if (!maison) {
    return (
      <View style={[s.ecran, { flex: 1, paddingTop: marge.top + 16 }]}>
        {avecAlertes && !!texte && <Text testID="annonce" style={[s.carte, s.texte]}>{`Notification reçue : ${texte}`}</Text>}
        {m.injoignable ? <PanneauInjoignable /> : <Text style={s.doux}>Lecture de la maison…</Text>}
      </View>
    );
  }

  const etat = etatMaison(maison.equipements, maison.alertes, mesures.data ?? [], m.coupees, !suffit(m.role, 'utilisateur'));
  const player = etatPlayer(mesures.data);
  const piece = maison.pieces.find((p) => p.id === choisie);
  const large = ecranLarge(fenetre);

  const case_ = (p: Piece, place: object) => {
    const { niveau, texte } = etatPiece(p.id, maison.equipements, etat);
    const a = APPARENCE[niveau];
    const ici = p.id === choisie;
    return (
      <Pressable key={p.id} accessibilityRole="button" accessibilityState={{ selected: ici }}
        accessibilityLabel={[p.nom, texte, ici ? 'choisie' : ''].filter(Boolean).join(', ')}
        onPress={() => setChoisie(ici ? '' : p.id)} style={[st.case, place]}>
        <View style={[st.piece, { backgroundColor: a.fond, borderColor: ici ? c.blanc : a.trait, borderStyle: niveau === 'sans' ? 'dashed' : 'solid' }]}>
          <Text numberOfLines={2} style={[st.nom, { color: a.encre }]}>{p.nom}</Text>
          <View style={st.etat}>
            <Icone name={a.icone} size={15} color={a.marque} />
            <Text style={[st.texte, { color: a.encre }]}>{texte}</Text>
          </View>
        </View>
      </Pressable>
    );
  };

  // Une passerelle dont l'alerte est ouverte est dite dans la liste des alertes.
  const passerelleDe = (a: Alerte) => etat.passerelles.find((p) => a.cible?.genre === 'mesure' && a.cible.id === p.id);
  const dites = new Set(avecAlertes ? maison.alertes.map((a) => passerelleDe(a)?.id) : []);
  const causes = etat.passerelles.filter((p) => !dites.has(p.id)).map((p) => (
    <View key={p.id} testID="passerelle" accessible style={[s.carte, { backgroundColor: c.panne }]}>
      <Text style={[s.section, { color: c.panneEncre }]}>{`${p.nom} ne répond plus`}</Text>
      {p.texte !== `${p.nom} ne répond plus` && <Text style={[s.texte, { color: c.panneEncre }]}>{p.texte}</Text>}
      <Text style={[s.texte, { color: c.panneEncre }]}>{detailPasserelle(p.id, maison.equipements)}</Text>
      {!!p.depuis && <Text style={[s.doux, { color: c.panneEncre }]}>{`Depuis le ${jourEtHeure(p.depuis)}`}</Text>}
    </View>
  ));
  // Avec les alertes à l'écran, ne restent ici que les pannes sans alerte, donc sans heure.
  const autres = etat.soucis.filter((x) => !etat.passerelles.includes(x) && !(avecAlertes && x.depuis));
  const detail = piece && (
    <View testID="piece-etat" style={cadre.cadre}>
      <Text style={[s.rubrique, { paddingHorizontal: 8 }]}>{piece.nom}</Text>
      {lignesDePiece(piece.id, maison.equipements, etat).map(({ constat, type }) => (
        <Ligne key={`${constat.id}-${constat.texte}`} constat={constat} icone={ICONES[type]} />
      ))}
    </View>
  );
  const soucis = (
    <View testID="soucis" style={{ gap: 10 }}>
      <Text style={s.rubrique}>Ce qui ne va pas</Text>
      {autres.length === 0 ? (
        <View style={cadre.cadre}>
          <Text style={[s.doux, cadre.vide]}>{etat.passerelles.length ? 'Rien d’autre.' : 'Rien à signaler.'}</Text>
        </View>
      ) : (
        <View style={cadre.cadre}>
          {autres.map((x) => {
            const type = maison.equipements.find((e) => e.id === x.id)?.type;
            return <Ligne key={`${x.id}-${x.texte}`} constat={x} icone={type && ICONES[type]} />;
          })}
        </View>
      )}
    </View>
  );
  const alertes = (
    <View testID="alertes" style={{ gap: 14 }}>
      <Text style={s.rubrique}>Alertes</Text>
      {autres.length > 0 && soucis}
      <ListeAlertes appelee={appelee} texte={texte}
        precision={(a) => (a.etat !== 'resolue' && passerelleDe(a) ? detailPasserelle(passerelleDe(a)!.id, maison.equipements) : '')} />
    </View>
  );
  const tele = player && (
    <View testID="television" style={{ gap: 10 }}>
      <Text style={s.rubrique}>Télévision</Text>
      <View style={cadre.cadre}><Ligne constat={player} icone="television" /></View>
    </View>
  );
  const schema = etatTechnique(mesures.data ?? [], maison.alertes, maison.equipements, m.versionHub && versionLisible(m.versionHub).replace(/^Hub /, ''));
  const bouton = (cle: Vue, nom: string, nombre: number) => {
    const ici = cle === vue || (cle === 'technique' && vue === 'configuration');
    const accent = accents[m.couleur];
    return (
      <Pressable key={cle} accessibilityRole="button" accessibilityState={{ selected: ici }}
        accessibilityLabel={nombre ? `${nom}, ${nombre} à voir` : nom} onPress={() => setVueChoisie(cle)}
        style={(e) => [st.vue, relief, ici && { backgroundColor: accent.fond }, vise(e) && [s.survol, { borderColor: ici ? c.blanc : accent.fond }]]}>
        <Text style={[s.texte, { fontWeight: '700', color: ici ? accent.encre : c.encre }]}>{nom}</Text>
        {nombre > 0 && <Text style={st.nombre}>{nombre}</Text>}
      </Pressable>
    );
  };
  const vues = technique && (
    <View testID="vues" style={st.vues}>
      {bouton('maison', 'Maison', etat.bilan.pannes + etat.bilan.surveiller)}
      {bouton('technique', 'Technique', schema.bilan.pannes + schema.bilan.surveiller)}
      {bouton('zigbee', 'Zigbee', 0)}
    </View>
  );
  const titre = <Text testID="bilan" accessibilityRole="header" style={s.titre}>{texteBilan(avecAlertes ? bilanAvecAlertes(etat, maison.alertes) : etat.bilan)}</Text>;
  const plan = <Disposition repere="plan-etat" pieces={maison.pieces} rendre={case_} contour={c.trait} hauteur={large ? Math.min(fenetre.height * 0.68, 600) : undefined} />;

  const vueMaison = large ? (
        <View style={[s.ecran, { flex: 1 }]}>
          {vues}
          {titre}
          <View style={st.colonnes}>
            <ScrollView testID="gauche" style={{ flex: 2 }} contentContainerStyle={{ gap: 14 }}>
              {causes}
              {plan}
            </ScrollView>
            <ScrollView testID="panneau" style={{ flex: 1 }} contentContainerStyle={{ gap: 14 }}>
              {detail || (!avecAlertes && soucis)}
              {avecAlertes && alertes}
              {tele}
            </ScrollView>
          </View>
        </View>
      ) : (
        <ScrollView contentContainerStyle={s.ecran} refreshControl={<RefreshControl refreshing={false} onRefresh={m.relire} />}>
          {vues}
          {titre}
          {avecAlertes && !!appelee && alertes}
          {causes}
          {plan}
          {detail || (!avecAlertes && soucis)}
          {avecAlertes && !appelee && alertes}
          {tele}
        </ScrollView>
      );
  let contenu = vueMaison;
  const voirGraphes = (genre: 'pi' | 'electricite') => {
    setFicheOuverte(genre === 'pi' ? 'raspberry_pi' : 'linky');
    setGraphesDe(genre);
  };
  if (vue === 'technique' && graphesDe) {
    contenu = <Historique depart={{ genre: graphesDe }} fermer={() => setGraphesDe(null)} />;
  } else if (vue === 'technique') {
    contenu = <Technique etat={schema} maison={etat} equipements={maison.equipements} icones={ICONES} large={large} titre={vues} lu={!!mesures.data} configuration={ouvrirConfiguration} depart={ficheOuverte} historique={() => voirGraphes('pi')} electricite={consultable ? () => voirGraphes('electricite') : undefined} />;
  } else if (vue === 'zigbee') {
    contenu = (
      <Zigbee carte={carte.data} pieces={maison.pieces} equipements={maison.equipements} etat={etat} large={large}
        hauteur={large ? Math.max(420, Math.min(fenetre.height * 0.68, 620)) : 480} titre={vues} icones={ICONES}
        relever={() => void relever()} attente={!!releve} refus={refus} />
    );
  } else if (vue === 'configuration') {
    contenu = (
      <Configuration lue={configuration.data} large={large} accent={accents[m.couleur]}
        origine={depuisReglages ? 'Réglages' : 'Technique'} retour={quitterConfiguration} />
    );
  }

  return (
    <View style={{ flex: 1, paddingTop: marge.top }}>
      {contenu}
      {m.injoignable && (
        <>
          <Voile />
          <PanneauInjoignable depuis={heure(maison.luLe)} />
        </>
      )}
      <Annonce />
    </View>
  );
}

const st = StyleSheet.create({
  colonnes: { flex: 1, flexDirection: 'row', gap: 16 },
  case: { padding: 2 },
  piece: { flex: 1, borderRadius: 4, padding: 6, gap: 4, borderWidth: 2, overflow: 'hidden' },
  nom: { fontSize: 14, lineHeight: 18, minHeight: 36, fontWeight: '700' },
  etat: { flexDirection: 'row', gap: 4, alignItems: 'flex-start' },
  texte: { fontSize: 13, flexShrink: 1 },
  vues: { flexDirection: 'row', gap: 10 },
  vue: { flex: 1, flexDirection: 'row', justifyContent: 'center', alignItems: 'center', gap: 8, minHeight: 48, borderRadius: 14, paddingHorizontal: 18, backgroundColor: c.controle },
  nombre: { minWidth: 22, textAlign: 'center', borderRadius: 11, backgroundColor: c.panne, color: c.panneEncre, fontSize: 13, fontWeight: '700' },
});
