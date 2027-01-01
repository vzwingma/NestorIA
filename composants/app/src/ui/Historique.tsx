// Écran « Historique » : une pièce, toute la maison, le chauffage ou le Raspberry Pi
// (E06 AD-81 à AD-87). Web et tablette seulement.
import { keepPreviousData, useQueries, useQuery, useQueryClient } from '@tanstack/react-query';
import { useCallback, useEffect, useState } from 'react';
import { Platform, Pressable, ScrollView, StyleSheet, Switch, Text, View } from 'react-native';
import {
  aUnAvant, cheminHistorique, debutDe, jourDe, PERIODES, titreDe, voisine,
  type Historique as Reponse, type Periode, type Serie,
} from '../domaine/historique';
import { aBandes } from '../domaine/bandes';
import { suffit } from '../domaine/role';
import { hier } from '../domaine/energie';
import { useMaison } from '../donnees/maison';
import type { Piece } from '../domaine/types';
import { accents, c, comparaison, sujets } from '../theme';
import { Bouton, Icone, relief, s } from './base';
import { AllumesDeLaPiece, ToutelaMaison, type Lues } from './Allumes';
import { Electricite } from './Energie';
import { ecranLarge, telephone } from './ecran';
import { useFenetre } from './fenetre';
import { Graphe, type Trace } from './Graphe';
import { useLire } from './lecture';

/** Une pièce, un thermostat, toute la maison, l'électricité ou le Raspberry Pi. */
export type Sujet = { genre: 'piece' | 'chauffage'; id: string } | { genre: 'maison' | 'electricite' | 'pi' };

const PI: [string, string, boolean][] = [
  ['temperatureC', 'Température', false],
  ['processeurPct', 'Processeur', true],
  ['memoirePct', 'Mémoire', true],
  ['disquePct', 'Disque', true],
];

/** Gardée seulement si la période était finie quand elle a été lue. */
function useDemande(periode: Periode, jour: string) {
  const lire = useLire();
  return (series: string[], fin = false) =>
    lire<Reponse>(['historique', series.join(','), periode, jour, fin], cheminHistorique(series, periode, jour, fin), (h, quand) => Date.parse(h.a) <= quand);
}

/** Les bandes viennent de plusieurs requêtes, lues l'une après l'autre (AD-89). */
function useLectures(paquets: string[][], periode: Periode, jour: string, bornes: (series: Serie[]) => void): Lues {
  const demande = useDemande(periode, jour);
  const lectures = useQueries({ queries: paquets.map((p) => demande(p, periode === 'semaine')) });
  const series = new Map<string, Serie>();
  const ratees = new Set<string>();
  const reponses = new Map<string, Reponse>();
  lectures.forEach((q, i) => {
    q.data?.series.forEach((x) => {
      series.set(x.serie, x);
      reponses.set(x.serie, q.data);
    });
    if (q.isError && !q.data) paquets[i].forEach((nom) => ratees.add(nom));
  });
  const nombre = series.size;
  useEffect(() => {
    if (nombre) bornes([...series.values()]);
    // Les séries changent avec leur nombre et avec le choix, porté par « bornes ».
  }, [nombre, bornes]);
    const ratee = lectures.find((q) => q.isError);
  const panne = ratee && {
    ancien: ratee.error?.message === '404',
    relire: () => lectures.forEach((q) => q.isError && void q.refetch()),
  };
  return { h: lectures.find((q) => q.data)?.data, series, reponses, ratees, panne };
}

interface Choix {
  periode: Periode;
  jour: string;
  curseur: number | null;
  pointer: (t: number | null) => void;
  /** Ce que la lecture apprend des flèches. */
  bornes: (series: Serie[]) => void;
}

/** La lecture d'un graphe : attente, panne, ou dessin. */
function Lecture({
  series, choix, renderGraphe,
}: Readonly<{ series: string[]; choix: Choix; renderGraphe: (h: Reponse) => React.ReactNode }>) {
  const demande = useDemande(choix.periode, choix.jour);
  const q = useQuery({ ...demande(series), placeholderData: keepPreviousData });
  // Une réponse d'un autre choix ne borne pas les flèches.
  const lue = q.isPlaceholderData ? undefined : q.data;
  const { bornes } = choix;
  useEffect(() => {
    if (lue) bornes(lue.series);
  }, [lue, bornes]);
  if (q.isError && (!q.data || q.isPlaceholderData)) {
    const ancien = q.error.message === '404';
    return (
      <View testID="historique-panne" style={st.panne}>
        <Text style={s.texte}>{ancien ? "Mettez à jour le hub pour voir l'historique." : "L'historique ne répond pas."}</Text>
        {!ancien && <Bouton titre="Réessayer" onPress={() => void q.refetch()} />}
      </View>
    );
  }
  if (!q.data) return <View style={st.attente}><Text style={s.doux}>Lecture…</Text></View>;
  return <View style={[st.graphe, q.isPlaceholderData && st.estompe]}>{renderGraphe(q.data)}</View>;
}

function Puce({ titre, choisie, accent, onPress, desactive = false, largeur, teintee = false }: Readonly<{
  titre: string; choisie: boolean; accent: { fond: string; encre: string }; onPress: () => void; desactive?: boolean;
  /** La même pour tous les boutons d'une rangée (E06-REQ-126). */
  largeur?: number;
  /** Colorée même quand elle n'est pas choisie. */
  teintee?: boolean;
}>) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ selected: choisie, disabled: desactive }}
      disabled={desactive}
      onPress={onPress}
      style={[
        st.puce, relief, !!largeur && { width: largeur, alignItems: 'center' },
        teintee && { backgroundColor: `${accent.fond}2E`, borderColor: accent.fond },
        choisie && { backgroundColor: accent.fond, borderColor: accent.fond }, desactive && st.estompe,
      ]}
    >
      <Text numberOfLines={1} style={[s.texte, teintee && { color: accent.fond }, choisie && { color: accent.encre, fontWeight: '700' }]}>{titre}</Text>
    </Pressable>
  );
}

// Largeurs des boutons d'une rangée : les sujets, puis les périodes.
const SUJET = 170;
const PERIODE = 112;

const couleurDePiece = (pieces: Piece[], serie: string) =>
  comparaison[pieces.findIndex((p) => serie.startsWith(p.mesure!.equipementId)) % comparaison.length];

export function Historique({ depart, fermer }: Readonly<{ depart: Sujet; fermer: () => void }>) {
  const m = useMaison();
  const accent = accents[m.couleur];
  const [sujet, setSujet] = useState(depart);
  // Les écrans traversés : « Retour » revient au précédent (E06-REQ-118).
  const [avantCelui, setAvantCelui] = useState<Sujet[]>([]);
  // L'électricité s'ouvre sur le mois (E08 AD-8).
  const [periode, setPeriode] = useState<Periode>(depart.genre === 'electricite' ? 'mois' : 'jour');
  const [choisi, setChoisi] = useState(() => jourDe(Date.now()));
  // Enedis publie le lendemain : pour l'électricité, hier est le dernier jour.
  const dernier = sujet.genre === 'electricite' ? hier() : jourDe(Date.now());
  const jour = choisi.localeCompare(dernier) > 0 ? dernier : choisi;
  const [compare, setCompare] = useState(false);
  const [curseur, setCurseur] = useState<number | null>(null);
  const [lues, setLues] = useState<{ cle: string; avant: boolean } | null>(null);
  const client = useQueryClient();
  const pointer = setCurseur;

  const equipements = m.maison?.equipements ?? [];
  // Les pièces qui ont quelque chose à montrer, et celles qui ont un capteur.
  const toutes = [...(m.maison?.pieces ?? [])].sort((a, b) => a.ordre - b.ordre);
  const listees = toutes.filter((p) => p.mesure || aBandes(equipements, p.id).length);
  const pieces = listees.filter((p) => p.mesure);
  const thermostats = (m.maison?.equipements ?? []).filter((e) => e.type === 'thermostat');
  const cle = `${periode} ${jour} ${JSON.stringify(sujet)}`;
  // Le graphe qui remonte le plus loin l'emporte.
  const reculer = useCallback(
    (avant: boolean) => setLues((l) => (l?.cle !== cle ? { cle, avant } : { cle, avant: l.avant || avant })),
    [cle],
  );
  const bornes = useCallback((series: Serie[]) => reculer(aUnAvant(periode, jour, series)), [reculer, periode, jour]);
  const choix: Choix = { periode, jour, curseur, pointer, bornes };
  const avant = lues?.cle === cle ? lues.avant : false;
  const apres = debutDe(periode, jour) < debutDe(periode, dernier);
  // Les bandes d'une pièce ou de la maison, avec les mêmes flèches.
  const useBandes = (paquets: string[][], periodeLue: Periode) => useLectures(paquets, periodeLue, jour, bornes);
  const choisirSujet = (nouveau: Sujet) => {
    setAvantCelui([]);
    setSujet(nouveau);
  };
  const revenir = () => {
    const precedent = avantCelui.at(-1);
    if (!precedent) return fermer();
    setAvantCelui(avantCelui.slice(0, -1));
    pointer(null);
    // « Toute la maison » se lit sur un jour.
    if (precedent.genre === 'maison') setPeriode('jour');
    setSujet(precedent);
  };
  const changer = (j: string) => {
    pointer(null);
    setChoisi(j);
  };

  /** Température puis humidité, deux graphes côte à côte (AD-82). */
  const courbesDeLaPiece = (id: string) => {
    const piece = pieces.find((p) => p.id === id);
    if (!piece) return null;
    return (['temperature', 'humidite'] as const).map((mesure) => {
      // Un capteur sans cette mesure n'est pas demandé : le hub refuserait tout.
      const mesuree = (p: Piece) => m.maison!.equipements.some((e) => e.id === p.mesure!.equipementId && e.capacites.includes(mesure));
      if (!mesuree(piece)) return null;
      const autres = compare ? pieces.filter((p) => p.id !== id && mesuree(p)) : [];
      const demandees = [piece, ...autres].slice(0, 8);
      const series = demandees.map((p) => `${p.mesure!.equipementId}.${mesure}`);
      const titre = mesure === 'temperature' ? 'Température' : 'Humidité';
      const trace = (x: Serie, couleur: string): Trace => ({
        serie: x, couleur, nom: demandees.find((p) => x.serie.startsWith(p.mesure!.equipementId))?.nom ?? '',
      });
      // La couleur suit la pièce, quelle que soit la pièce choisie.
      const couleurDeLaSerie = (serie: string) => couleurDePiece(pieces, serie);
      return (
        <Lecture
          key={mesure}
          series={series}
          choix={choix}
          renderGraphe={(h) => {
            const ici = h.series.find((x) => x.serie === series[0]) ?? h.series[0];
            return (
              <Graphe
                titre={titre}
                lieu={piece.nom}
                historique={h}
                principales={[trace(ici, accent.fond)]}
                autres={h.series.filter((x) => x !== ici).map((x) => trace(x, couleurDeLaSerie(x.serie)))}
                curseur={curseur}
                pointer={pointer}
              />
            );
          }}
        />
      );
    });
  };

  const desBandes = sujet.genre === 'piece' ? aBandes(equipements, sujet.id) : [];
  let graphes: React.ReactNode;
  if (sujet.genre === 'piece') {
    graphes = (
      <>
        {courbesDeLaPiece(sujet.id)}
        {desBandes.length > 0 && <AllumesDeLaPiece key={`${sujet.id}-${periode}`} equipements={desBandes} periode={periode} useLire={useBandes} accent={accent.fond} />}
      </>
    );
  } else if (sujet.genre === 'maison') {
    graphes = (
      <ToutelaMaison
        key={jour}
        pieces={toutes}
        equipements={equipements}
        useLire={useBandes}
        accent={accent.fond}
        ouvrir={(id) => {
          setAvantCelui([...avantCelui, sujet]);
          setSujet({ genre: 'piece', id });
        }}
      />
    );
  } else if (sujet.genre === 'electricite') {
    graphes = <Electricite periode={periode} jour={jour} accent={accent.fond} reculer={reculer} />;
  } else if (sujet.genre === 'chauffage') {
    const series = [`${sujet.id}.temperature`, `${sujet.id}.consigne`];
    graphes = (
      <Lecture
        series={series}
        choix={choix}
        renderGraphe={(h) => (
          <Graphe
            titre="Chauffage"
            historique={h}
            principales={h.series.map((x) =>
              x.serie.endsWith('.consigne')
                ? { serie: x, nom: 'Consigne', couleur: c.encre, marches: true }
                : { serie: x, nom: 'Mesure', couleur: accent.fond })}
            curseur={curseur}
            pointer={pointer}
          />
        )}
      />
    );
  } else {
    graphes = PI.map(([champ, titre, entiere]) => (
      <Lecture
        key={champ}
        series={[`raspberry_pi.${champ}`]}
        choix={choix}
        renderGraphe={(h) => (
          <Graphe titre={titre} historique={h} entiere={entiere} principales={[{ serie: h.series[0], nom: titre, couleur: accent.fond }]} curseur={curseur} pointer={pointer} />
        )}
      />
    ));
  }

  return (
    <ScrollView testID="historique" contentContainerStyle={s.ecran}>
      <View style={st.entete}>
        <Pressable accessibilityRole="button" accessibilityLabel="Retour" onPress={revenir} style={[st.rond, relief]}>
          <Icone name="chevron-left" size={26} color={c.encre} />
        </Pressable>
        <Text accessibilityRole="header" style={[s.titre, st.titre]}>{sujet.genre === 'pi' ? 'Historique du Raspberry Pi' : 'Historique'}</Text>
        {PERIODES.map(([valeur, titre]) => (
          <Puce key={valeur} titre={titre} largeur={PERIODE} accent={accent} choisie={periode === valeur} desactive={sujet.genre === 'maison' && valeur !== 'jour'} onPress={() => { pointer(null); setPeriode(valeur); }} />
        ))}
      </View>
      {sujet.genre !== 'pi' && (
        <View testID="sujets" style={s.ligne}>
          <Puce titre="Toute la maison" largeur={SUJET} accent={accent} choisie={sujet.genre === 'maison'} onPress={() => { pointer(null); setPeriode('jour'); choisirSujet({ genre: 'maison' }); }} />
          {listees.map((p) => (
            <Puce key={p.id} titre={p.nom} largeur={SUJET} accent={accent} choisie={sujet.genre === 'piece' && sujet.id === p.id} onPress={() => choisirSujet({ genre: 'piece', id: p.id })} />
          ))}
          {thermostats.map((t) => (
            <Puce key={t.id} titre={t.nom} largeur={SUJET} teintee accent={sujets.chauffage} choisie={sujet.genre === 'chauffage' && sujet.id === t.id} onPress={() => choisirSujet({ genre: 'chauffage', id: t.id })} />
          ))}
          <Puce titre="Électricité" largeur={SUJET} teintee accent={sujets.electricite} choisie={sujet.genre === 'electricite'} onPress={() => { pointer(null); setPeriode('mois'); setChoisi(jourDe(Date.now())); choisirSujet({ genre: 'electricite' }); }} />
        </View>
      )}
      <View style={st.periode}>
        <Puce titre="‹ Précédent" accent={accent} choisie={false} desactive={!avant} onPress={() => changer(voisine(periode, jour, -1))} />
        <Text testID="periode" style={[s.section, st.titre]}>{titreDe(periode, jour)}</Text>
        <Puce titre="Suivant ›" accent={accent} choisie={false} desactive={!apres} onPress={() => changer(voisine(periode, jour, 1))} />
        {/* Sur le web, « tirer vers le bas » n'existe pas (AD-86). */}
        {!apres && <Puce titre="Actualiser" accent={accent} choisie={false} onPress={() => void client.invalidateQueries({ queryKey: [sujet.genre === 'electricite' ? 'energie' : 'historique'] })} />}
      </View>
      {sujet.genre === 'chauffage' && <Text style={s.doux}>Trait plein : température mesurée. Pointillés : consigne.</Text>}
      <View style={st.graphes}>{graphes}</View>
      {sujet.genre === 'piece' && pieces.length > 1 && pieces.some((p) => p.id === sujet.id) && (
        <View style={st.comparer}>
          <Text style={s.texte}>Comparer aux autres pièces</Text>
          <Switch
            accessibilityLabel="Comparer aux autres pièces"
            value={compare}
            onValueChange={setCompare}
            trackColor={{ true: accent.fond, false: c.controle }}
            thumbColor={c.encre}
            // Version web : sans elle, le bouton allumé prend un vert étranger au thème.
            {...({ activeThumbColor: c.blanc } as object)}
          />
        </View>
      )}
    </ScrollView>
  );
}

const st = StyleSheet.create({
  entete: { flexDirection: 'row', alignItems: 'center', gap: 8, flexWrap: 'wrap' },
  titre: { flex: 1 },
  rond: { width: 44, height: 44, borderRadius: 22, alignItems: 'center', justifyContent: 'center', backgroundColor: c.controle },
  puce: { minHeight: 40, paddingHorizontal: 16, borderRadius: 20, justifyContent: 'center', backgroundColor: c.surface },
  periode: { flexDirection: 'row', alignItems: 'center', gap: 12 },
  graphes: { flexDirection: 'row', flexWrap: 'wrap', gap: 14, alignItems: 'stretch' },
  graphe: { flexGrow: 1, flexBasis: 420 },
  estompe: { opacity: 0.45 },
  attente: { flexGrow: 1, flexBasis: 420, minHeight: 300, borderRadius: 16, backgroundColor: c.surface, alignItems: 'center', justifyContent: 'center' },
  panne: { flexGrow: 1, flexBasis: 420, minHeight: 300, borderRadius: 16, backgroundColor: c.surface, alignItems: 'center', justifyContent: 'center', gap: 12 },
  comparer: { flexDirection: 'row', alignItems: 'center', gap: 16, alignSelf: 'flex-start', backgroundColor: c.surface, borderRadius: 14, padding: 14 },
});

/** L'historique se voit sur le web en écran large, jamais pour un invité (E06 AD-81). */
export function useConsultable(): boolean {
  const { role } = useMaison();
  const fenetre = useFenetre();
  return Platform.OS === 'web' && ecranLarge(fenetre) && !telephone() && suffit(role, 'utilisateur');
}
