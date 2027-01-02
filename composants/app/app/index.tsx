// Onglet Maison : bandeau de la phase, plan, pièce choisie (EXPERIENCE.md).
import { router } from 'expo-router';
import { useEffect, useState } from 'react';
import { RefreshControl, ScrollView, StyleSheet, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import {
  aUneTuile, estLumiere, estMixte, estVolets, etatEquipement, etatGroupe, groupesDe,
  nomPhase, pluriel, resumeVolets, statut, TOUS_VOLETS,
} from '../src/domaine/affichage';
import { etatChauffage, releve } from '../src/domaine/chauffage';
import { aBandes } from '../src/domaine/bandes';
import { dateDeFin } from '../src/domaine/invites';
import type { Equipement, Groupe } from '../src/domaine/types';
import { sensDe } from '../src/domaine/volet';
import { useMaison } from '../src/donnees/maison';
import { ecranLarge } from '../src/ui/ecran';
import { useFenetre } from '../src/ui/fenetre';
import * as stockage from '../src/donnees/stockage';
import { Historique, useConsultable, type Sujet } from '../src/ui/Historique';
import { accents, c, phases } from '../src/theme';
import { Bouton, Feuille, Icone, s, type NomIcone } from '../src/ui/base';
import { Mesure } from '../src/ui/Mesure';
import { CarteNotifications } from '../src/ui/Notifications';
import { PanneauInjoignable } from '../src/ui/Injoignable';
import { Plan } from '../src/ui/Plan';
import { Rappels } from '../src/ui/Rappels';
import { ReglageGroupe, ReglageLumiere, ReglageVolet } from '../src/ui/Reglage';
import { Surcouches } from '../src/ui/Surcouches';
import { Tuile } from '../src/ui/Tuile';

// La pièce ouverte, dans son cadre.
const st = StyleSheet.create({
  piece: { backgroundColor: c.bandeau, borderWidth: 1, borderColor: 'rgba(255,255,255,0.18)', borderRadius: 20, padding: 12, gap: 14 },
  // Écran large en paysage : le plan sur les deux tiers, la pièce à droite.
  colonnes: { flex: 1, flexDirection: 'row', gap: 16, padding: 16 },
  gauche: { flex: 2 },
  droite: { flex: 1, alignSelf: 'flex-start' },
  // Le statut se lit seulement : à plat, sans le relief de ce qui se touche.
  statut: { flexDirection: 'row', flexWrap: 'wrap', columnGap: 18, rowGap: 8, alignItems: 'center' },
  statutPiece: { backgroundColor: c.fond, borderRadius: 12, padding: 10 },
  maison: { borderWidth: 1, borderColor: c.controle, borderRadius: 20, padding: 10, gap: 10 },
});

const ouverture = (v: boolean | undefined) => {
  if (v === undefined) return 'inconnu';
  return v ? 'ouverte' : 'fermée';
};

function Etat({ icone, texte, encre }: Readonly<{ icone: NomIcone; texte: string; encre: string }>) {
  return (
    <View style={[s.ligne, { gap: 4 }]}>
      <Icone name={icone} size={18} color={encre} />
      <Text style={[s.texte, { color: encre }]}>{texte}</Text>
    </View>
  );
}

// Absents aussi dit par le contour du plan.
const PRESENCE: Record<string, [NomIcone, string]> = {
  presents: ['home-account', 'Présents'],
  absents: ['home-export-outline', 'Absents'],
};

export default function EcranMaison() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const fenetre = useFenetre();
  const [zone, setZone] = useState({ width: 0, height: 0 });
  const [choisie, setChoisie] = useState('');
  const [reglage, setReglage] = useState('');
  const [confirmation, setConfirmation] = useState(false);
  const [appris, setAppris] = useState(false);
  const [historique, setHistorique] = useState<Sujet | null>(null);
  const consultable = useConsultable();

  useEffect(() => {
    void stockage.lire<boolean>('appui-long').then((v) => setAppris(!!v));
  }, []);

  const maison = m.maison;
  if (!maison) {
    return (
      <View style={[s.ecran, { flex: 1, paddingTop: marge.top + 16 }]}>
        {m.injoignable ? <PanneauInjoignable /> : <Text style={s.doux}>Lecture de la maison…</Text>}
      </View>
    );
  }

  const accent = accents[m.couleur];
  const allumage = (n: number) => `${pluriel(n, 'lumière')} ${n > 1 ? 'allumées' : 'allumée'}`;
  // Aucune pièce ouverte au départ ; un second appui sur la pièce la referme.
  const piece = maison.pieces.find((p) => p.id === choisie);
  const phase = String(statut(maison.statuts, 'phase')?.valeur ?? 'inconnue');
  const bandeau = phases[phase] ?? phases.inconnue;
  const lumieres = maison.equipements.filter((e) => estLumiere(e) && e.etat.marche && e.disponibilite !== 'injoignable');
  const voletsOuverts = maison.equipements.filter((e) => e.type === 'volet' && e.etat.ouvert);
  const toutes = maison.groupes.find((g) => g.alias === 'toutes-lumieres');
  const tousVolets = maison.groupes.find((g) => g.alias === TOUS_VOLETS);

  const choisir = (id: string) => setChoisie((avant) => (avant === id ? '' : id));
  const regler = (id: string) => {
    if (m.injoignable) return;
    setReglage(id);
    setAppris(true);
    stockage.garder('appui-long', true);
  };

  const tuileEquipement = (e: Equipement) => {
    const coupee = m.coupees.has(e.id);
    const panne = !coupee && e.disponibilite === 'injoignable';
    let fond = c.surface;
    let encre = c.encre;
    if (coupee) encre = c.encreDouce;
    else if (panne) [fond, encre] = [c.panne, c.panneEncre];
    else if (e.type === 'volet' && e.etat.ouvert) fond = c.voletOuvert;
    else if (e.etat.marche) [fond, encre] = [accent.fond, accent.encre];
    const volet = e.type === 'volet';
    let icone: 'window-shutter' | 'power-socket-fr' | 'lightbulb-outline' | 'power-plug-off-outline' = 'lightbulb-outline';
    if (coupee) icone = 'power-plug-off-outline';
    else if (volet) icone = 'window-shutter';
    else if (e.type === 'prise') icone = 'power-socket-fr';
    return (
      <Tuile
        key={e.id}
        nom={e.nom}
        etat={etatEquipement(e, coupee)}
        icone={icone}
        fond={fond}
        encre={encre}
        attente={m.attente.has(e.id)}
        bloquee={m.injoignable || coupee || panne}
        coupee={coupee}
        volet={volet && !coupee ? { position: e.etat.position, sens: e.mouvement && sensDe(e.mouvement.cible, e.etat.position) } : undefined}
        onPress={() => {
          if (!volet) void m.commander(e, 'marche', !e.etat.marche);
          else if (e.mouvement) regler(e.id);
          else void m.commander(e, 'ouvert', !e.etat.ouvert);
        }}
        onLongPress={volet || estLumiere(e) ? () => regler(e.id) : undefined}
      />
    );
  };

  const tuileGroupe = (g: Groupe) => {
    const volets = estVolets(g);
    const actif = volets ? g.etat.ouvert?.valeur : g.etat.marche?.valeur;
    let fond = c.surface;
    let encre = c.encre;
    if (actif && volets) fond = c.voletOuvert;
    else if (actif) [fond, encre] = [accent.fond, accent.encre];
    const membres = maison.equipements.filter((e) => g.equipementIds.includes(e.id));
    const enCours = membres.find((e) => e.mouvement);
    return (
      <Tuile
        key={g.id}
        nom={g.nom}
        etat={etatGroupe(g, maison.equipements)}
        icone={volets ? 'window-shutter' : 'lightbulb-group-outline'}
        volets={volets ? membres.map((e) => ({ id: e.id, position: e.etat.position, sens: e.mouvement && sensDe(e.mouvement.cible, e.etat.position) })) : undefined}
        fond={fond}
        encre={encre}
        attente={m.attente.has(g.id)}
        bloquee={m.injoignable}
        onPress={() => {
          // Un groupe mixte ou en mouvement n'est pas commandé au hasard (E06 AD-93).
          if (estMixte(g) || (volets && enCours)) regler(g.id);
          // Fermer toute la maison se confirme, comme par le raccourci.
          else if (g.alias === TOUS_VOLETS && actif) setConfirmation(true);
          else void m.commanderGroupe(g, volets ? 'ouvert' : 'marche', !actif);
        }}
        onLongPress={() => regler(g.id)}
      />
    );
  };

  const ici = maison.equipements.filter((e) => e.pieceId === piece?.id);
  const ouvertures = ici.filter((e) => e.type === 'capteur_ouverture');
  const mesures = piece ? releve(piece, maison) : null;
  const mesuree = !!(mesures?.temperature ?? mesures?.humidite);
  const regle = maison.equipements.find((e) => e.id === reglage);
  const groupeRegle = maison.groupes.find((g) => g.id === reglage);
  const groupes = groupesDe(maison.groupes, maison.equipements, piece?.id ?? '');

  const large = ecranLarge(fenetre);
  const volets = maison.equipements.filter((e) => e.type === 'volet');
  const [iconePresence, textePresence] = PRESENCE[String(statut(maison.statuts, 'presence')?.valeur)] ?? ['home-search-outline', 'Présence inconnue'];
  const raccourcis = (
    <View testID="raccourcis" style={s.ligne}>
      {toutes && (
        <Bouton large titre="Tout éteindre" fond={large ? undefined : bandeau.bouton} encre={large ? undefined : bandeau.boutonEncre}
          desactive={m.injoignable || m.attente.has(toutes.id) || lumieres.length === 0}
          onPress={() => void m.commanderGroupe(toutes, 'marche', false)} />
      )}
      {tousVolets && (
        <Bouton large titre="Fermer les volets" fond={large ? undefined : bandeau.bouton} encre={large ? undefined : bandeau.boutonEncre}
          desactive={m.injoignable || m.attente.has(tousVolets.id) || voletsOuverts.length === 0}
          onPress={() => setConfirmation(true)} />
      )}
    </View>
  );
  const entete = (
    <View testID="bandeau" style={[s.ecran, { backgroundColor: bandeau.fond }]}>
      <View style={[s.ligne, { justifyContent: 'space-between' }]}>
        <Text style={[s.titre, { color: bandeau.encre }]}>{nomPhase(phase)}</Text>
        {m.voie === 'distante' && (
          <View testID="a-distance" style={[s.ligne, { gap: 4 }]}>
            <Icone name="cloud-outline" size={18} color={bandeau.encre} />
            <Text style={[s.texte, { color: bandeau.encre }]}>À distance</Text>
          </View>
        )}
      </View>
      {!!m.finInvite && <Text testID="fin-invite" style={[s.texte, { color: bandeau.encre }]}>{`Accès invité jusqu'au ${dateDeFin(m.finInvite)}`}</Text>}
      <View testID="statut" style={st.statut}>
        <Etat icone="lightbulb-outline" encre={bandeau.encre} texte={lumieres.length === 0 ? 'Aucune lumière allumée' : allumage(lumieres.length)} />
        {volets.length > 0 && <Etat icone="window-shutter" encre={bandeau.encre} texte={resumeVolets(volets).texte} />}
        {!m.injoignable && <Etat icone={iconePresence} encre={bandeau.encre} texte={textePresence} />}
      </View>
      {!large && raccourcis}
    </View>
  );
  const detail = piece && (
    <View testID="piece" style={st.piece}>
    <Text style={s.section}>{piece.nom}</Text>
    {/* Mesures et ouvertures : à plat, pour ne pas les prendre pour des boutons. */}
    {(mesuree || ouvertures.length > 0) && (
      <View testID="statut-piece" style={[st.statut, st.statutPiece]}>
        {mesuree && (
          <View testID="releves" accessible style={[s.ligne, { flexWrap: 'nowrap' }]}>
            <Icone name="thermometer" size={26} color={c.encreDouce} />
            <Mesure releve={mesures!} />
          </View>
        )}
        {ouvertures.length > 0 && (
          <View testID="ouvertures" style={{ gap: 6 }}>
            {ouvertures.map((o) => {
              const oubli = maison.alertes.find((a) => a.type === 'ouverture_oubliee' && a.cible?.id === o.id);
              return (
                <View key={o.id} style={{ gap: 6 }}>
                  <View accessible style={[s.ligne, { flexWrap: 'nowrap' }]}>
                    <Icone name={o.etat.ouvert ? 'window-open-variant' : 'window-closed-variant'} size={20} color={o.etat.ouvert ? c.attention : c.encreDouce} />
                    <Text style={s.doux}>{o.nom}</Text>
                    <Text style={o.etat.ouvert ? [s.texte, { color: c.attention, fontWeight: '700' }] : s.doux}>{ouverture(o.etat.ouvert)}</Text>
                  </View>
                  {oubli && <Rappels alerte={oubli} />}
                </View>
              );
            })}
          </View>
        )}
      </View>
    )}
    <View testID="tuiles" style={s.ligne}>
      {ici.filter(aUneTuile).map(tuileEquipement)}
      {/* Le thermostat se règle dans son onglet (E06 AD-51). */}
      {ici.filter((e) => e.type === 'thermostat').map((e) => (
        <Tuile key={e.id} nom={e.nom} etat={etatChauffage(e)} icone="thermometer"
          fond={e.disponibilite === 'injoignable' ? c.panne : c.surface} encre={e.disponibilite === 'injoignable' ? c.panneEncre : c.encre}
          attente={false} bloquee={false} onPress={() => router.navigate('/temperatures')} />
      ))}
    </View>
    {!appris && <Text style={s.doux}>Appui long sur une tuile pour régler</Text>}
    {groupes.ici.length > 0 && (
      <>
        <Text style={s.intertitre}>Groupes de la pièce</Text>
        <View testID="groupes-piece" style={s.ligne}>{groupes.ici.map(tuileGroupe)}</View>
      </>
    )}
    {consultable && (piece.mesure || aBandes(maison.equipements, piece.id).length > 0) && (
      <Bouton titre="Voir l'historique" onPress={() => setHistorique({ genre: 'piece', id: piece.id })} />
    )}
    </View>
  );
  // Sur écran large, les raccourcis de toute la maison rejoignent ses groupes.
  const maisonEntiere = (large || groupes.autres.length > 0) && (
    <View testID="maison" style={[st.maison, !large && { marginTop: 12 }]}>
      <Text style={s.intertitre}>{piece ? 'Autres groupes de la maison' : 'Groupes de la maison'}</Text>
      {large && raccourcis}
      {groupes.autres.length > 0 && <View testID="groupes" style={s.ligne}>{groupes.autres.map(tuileGroupe)}</View>}
      {consultable && <Bouton titre="Historique de la maison" onPress={() => setHistorique({ genre: 'maison' })} />}
    </View>
  );
  // La pièce choisie reste ouverte au retour (E06-REQ-118).
  if (consultable && historique) {
    return (
      <View style={{ flex: 1, paddingTop: marge.top }}>
        <Historique depart={historique} fermer={() => setHistorique(null)} />
        <Surcouches />
      </View>
    );
  }

  // Le plan et le panneau ont le même haut et le même bas.
  const hauteurPlan = Math.max(280, Math.min(zone.width * 0.9, zone.height));

  return (
    <View style={{ flex: 1 }}>
      {/* La barre d'état garde la couleur du bandeau, et rien ne défile dessous. */}
      <View style={{ height: marge.top, backgroundColor: bandeau.fond }} />
      {large ? (
        <>
          {entete}
          <View style={st.colonnes}>
            <View testID="gauche" style={st.gauche} onLayout={(e) => setZone(e.nativeEvent.layout)}>
              <ScrollView>
                <Plan maison={maison} choisie={choisie} choisir={choisir} accent={accent} injoignable={m.injoignable} hauteur={hauteurPlan} />
              </ScrollView>
            </View>
            <View testID="panneau" style={[st.droite, { height: hauteurPlan }]}>
              <ScrollView contentContainerStyle={{ gap: 14 }}>
                {detail}
                {maisonEntiere}
                {!piece && <Text style={s.doux}>Touchez une pièce du plan pour la commander.</Text>}
              </ScrollView>
            </View>
          </View>
        </>
      ) : (
        <ScrollView refreshControl={<RefreshControl refreshing={false} onRefresh={m.relire} />}>
          {entete}
          <View style={s.ecran}>
            <CarteNotifications />
            <Plan maison={maison} choisie={choisie} choisir={choisir} accent={accent} injoignable={m.injoignable} />
            {detail}
            {maisonEntiere}
          </View>
        </ScrollView>
      )}

      <Surcouches />

      {regle?.type === 'volet' && (
        <ReglageVolet nom={regle.nom} etat={etatEquipement(regle, false)} position={regle.mouvement?.cible ?? regle.etat.position}
          accent={accent.fond} fermer={() => setReglage('')} commander={(p) => void m.commander(regle, 'position', p)} />
      )}
      {regle && estLumiere(regle) && (
        <ReglageLumiere nom={regle.nom} etat={etatEquipement(regle, false)} allumee={!!regle.etat.marche} niveau={regle.etat.niveau} variable={regle.capacites.includes('niveau')}
          accent={accent.fond} fermer={() => setReglage('')} commander={(cap, v) => void m.commander(regle, cap, v)} />
      )}
      {groupeRegle && (
        <ReglageGroupe groupe={groupeRegle} equipements={maison.equipements} coupees={m.coupees} accent={accent.fond}
          fermer={() => setReglage('')} commander={(cap, v) => void m.commanderGroupe(groupeRegle, cap, v)} />
      )}
      {confirmation && tousVolets && (
        <Feuille titre="Fermer tous les volets ?" fermer={() => setConfirmation(false)}>
          <Text style={s.texte}>
            {voletsOuverts.length > 1 ? `${voletsOuverts.length} volets sont ouverts.` : '1 volet est ouvert.'} Vérifiez que personne n'est sur le balcon.
          </Text>
          <View testID="choix" style={[s.ligne, { flexWrap: 'nowrap' }]}>
            <Bouton large titre="Annuler" onPress={() => setConfirmation(false)} />
            <Bouton large titre="Fermer" fond={accent.fond} encre={accent.encre} onPress={() => {
              setConfirmation(false);
              void m.commanderGroupe(tousVolets, 'ouvert', false);
            }} />
          </View>
        </Feuille>
      )}
    </View>
  );
}
