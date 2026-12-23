// Onglet Maison : bandeau de la phase, plan, pièce choisie (EXPERIENCE.md).
import { useEffect, useState } from 'react';
import { Linking, RefreshControl, ScrollView, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import {
  aUneTuile, estCoupeeAuMur, estLumiere, estVolets, etatEquipement, etatGroupe, groupesACheval, groupesDe,
  heure, nomPhase, statut,
} from '../src/domaine/affichage';
import type { Equipement, Groupe } from '../src/domaine/types';
import { useMaison } from '../src/donnees/maison';
import * as stockage from '../src/donnees/stockage';
import { accents, c, phases } from '../src/theme';
import { Bouton, Feuille, s } from '../src/ui/base';
import { Plan } from '../src/ui/Plan';
import { ReglageLumiere, ReglageVolet } from '../src/ui/Reglage';
import { Tuile } from '../src/ui/Tuile';

const pluriel = (n: number, mot: string) => `${n} ${mot}${n > 1 ? 's' : ''}`;
const ouverture = (v: boolean | undefined) => {
  if (v === undefined) return 'inconnu';
  return v ? 'ouverte' : 'fermée';
};

function PanneauInjoignable({ depuis }: Readonly<{ depuis?: string }>) {
  const m = useMaison();
  return (
    <View style={[s.carte, { backgroundColor: c.panne }, depuis ? { position: 'absolute', left: 16, right: 16, bottom: 16 } : null]}>
      <Text style={[s.section, { color: c.panneEncre }]}>La maison ne répond pas</Text>
      <Text style={[s.texte, { color: c.panneEncre }]}>
        {m.reseauInterdit ? 'Autorisez l’accès au réseau local.' : 'Vérifiez le Wi-Fi de la maison.'}
        {depuis ? ` Dernier état connu à ${depuis}.` : ''}
      </Text>
      {m.reseauInterdit && <Bouton titre="Ouvrir les réglages Android" onPress={() => void Linking.openSettings()} />}
      <Bouton titre="Réessayer maintenant" onPress={m.relire} />
    </View>
  );
}

export default function EcranMaison() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const [choisie, setChoisie] = useState('');
  const [reglage, setReglage] = useState('');
  const [confirmation, setConfirmation] = useState(false);
  const [appris, setAppris] = useState(false);

  useEffect(() => {
    void stockage.lire<string>('piece').then((p) => p && setChoisie(p));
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
  const piece = maison.pieces.find((p) => p.id === choisie) ?? maison.pieces[0];
  const phase = String(statut(maison.statuts, 'phase')?.valeur ?? 'inconnue');
  const bandeau = phases[phase] ?? phases.inconnue;
  const lumieres = maison.equipements.filter((e) => estLumiere(e) && e.etat.marche && e.disponibilite !== 'injoignable');
  const voletsOuverts = maison.equipements.filter((e) => e.type === 'volet' && e.etat.ouvert);
  const toutes = maison.groupes.find((g) => g.alias === 'toutes-lumieres');
  const tousVolets = maison.groupes.find((g) => g.alias === 'tous-volets');

  const choisir = (id: string) => {
    setChoisie(id);
    stockage.garder('piece', id);
  };
  const regler = (id: string) => {
    if (m.injoignable) return;
    setReglage(id);
    setAppris(true);
    stockage.garder('appui-long', true);
  };

  const tuileEquipement = (e: Equipement) => {
    const coupee = estCoupeeAuMur(m.carte, e.id);
    const panne = !coupee && e.disponibilite === 'injoignable';
    let fond = c.surface;
    let encre = c.encre;
    if (panne) [fond, encre] = [c.panne, c.panneEncre];
    else if (e.type === 'volet' && e.etat.ouvert) fond = c.voletOuvert;
    else if (!coupee && e.etat.marche) [fond, encre] = [accent.fond, accent.encre];
    const volet = e.type === 'volet';
    let icone: 'window-shutter' | 'power-socket-fr' | 'lightbulb-outline' = 'lightbulb-outline';
    if (volet) icone = 'window-shutter';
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
    return (
      <Tuile
        key={g.id}
        nom={g.nom}
        etat={etatGroupe(g, maison.equipements)}
        icone={volets ? 'window-shutter' : 'lightbulb-group-outline'}
        fond={fond}
        encre={encre}
        attente={m.attente.has(g.id)}
        bloquee={m.injoignable}
        // État mixte : un appui éteint ou ferme.
        onPress={() => void m.commanderGroupe(g, volets ? 'ouvert' : 'marche', !actif)}
      />
    );
  };

  const ici = maison.equipements.filter((e) => e.pieceId === piece.id);
  const faits = [
    ...ici.filter((e) => e.type === 'capteur_ouverture').map((o) => `${o.nom} : ${ouverture(o.etat.ouvert)}`),
    piece.mesure?.temperature !== undefined ? `${piece.mesure.temperature.toLocaleString('fr-FR')}°` : '',
    piece.mesure?.humidite !== undefined ? `${piece.mesure.humidite} % d'humidité` : '',
  ].filter(Boolean);
  const regle = maison.equipements.find((e) => e.id === reglage);
  const aCheval = groupesACheval(maison.groupes, maison.equipements, maison.pieces).filter(
    (g) => g.alias !== 'toutes-lumieres' && g.alias !== 'tous-volets',
  );

  return (
    <View style={{ flex: 1 }}>
      <ScrollView refreshControl={<RefreshControl refreshing={false} onRefresh={m.relire} />}>
        <View testID="bandeau" style={[s.ecran, { backgroundColor: bandeau.fond, paddingTop: marge.top + 16 }]}>
          <Text style={[s.titre, { color: bandeau.encre }]}>{nomPhase(phase)}</Text>
          <Text style={[s.texte, { color: bandeau.encre }]}>
            {lumieres.length === 0 ? 'Aucune lumière allumée' : `${pluriel(lumieres.length, 'lumière')} allumée${lumieres.length > 1 ? 's' : ''}`}
          </Text>
          <View style={s.ligne}>
            {toutes && (
              <Bouton titre="Tout éteindre" fond={bandeau.bouton} encre={bandeau.boutonEncre} desactive={m.injoignable || m.attente.has(toutes.id)}
                onPress={() => { if (lumieres.length) void m.commanderGroupe(toutes, 'marche', false); }} />
            )}
            {tousVolets && (
              <Bouton titre="Fermer les volets" fond={bandeau.bouton} encre={bandeau.boutonEncre} desactive={m.injoignable || m.attente.has(tousVolets.id)}
                onPress={() => { if (voletsOuverts.length) setConfirmation(true); }} />
            )}
          </View>
        </View>

        <View style={s.ecran}>
          <Plan maison={maison} choisie={piece.id} choisir={choisir} accent={accent} injoignable={m.injoignable} />
          <Text style={s.section}>{piece.nom}</Text>
          <Text style={s.doux}>{faits.join(' · ')}</Text>
          <View testID="tuiles" style={s.ligne}>
            {ici.filter(aUneTuile).map(tuileEquipement)}
            {groupesDe(maison.groupes, maison.equipements, piece.id).map(tuileGroupe)}
          </View>
          {!appris && <Text style={s.doux}>Appui long sur une tuile pour régler</Text>}
          {aCheval.length > 0 && (
            <>
              <Text style={s.section}>Groupes</Text>
              <View testID="groupes" style={s.ligne}>{aCheval.map(tuileGroupe)}</View>
            </>
          )}
        </View>
      </ScrollView>

      {/* Maison injoignable : dernier état connu, grisé et sans commande. */}
      {m.injoignable && (
        <>
          <View pointerEvents="none" style={{ position: 'absolute', top: 0, right: 0, bottom: 0, left: 0, backgroundColor: 'rgba(11,19,38,0.55)' }} />
          <PanneauInjoignable depuis={heure(maison.luLe)} />
        </>
      )}
      {!!m.message && (
        <View accessibilityLiveRegion="polite" style={[s.carte, { position: 'absolute', left: 16, right: 16, bottom: 16, backgroundColor: c.controle }]}>
          <Text testID="message" style={s.texte}>{m.message}</Text>
        </View>
      )}

      {regle?.type === 'volet' && (
        <ReglageVolet nom={regle.nom} etat={etatEquipement(regle, false)} position={regle.mouvement?.cible ?? regle.etat.position}
          accent={accent.fond} fermer={() => setReglage('')} commander={(p) => void m.commander(regle, 'position', p)} />
      )}
      {regle && estLumiere(regle) && (
        <ReglageLumiere nom={regle.nom} etat={etatEquipement(regle, false)} niveau={regle.etat.niveau} variable={regle.capacites.includes('niveau')}
          accent={accent.fond} fermer={() => setReglage('')} commander={(cap, v) => void m.commander(regle, cap, v)} />
      )}
      {confirmation && tousVolets && (
        <Feuille titre="Fermer tous les volets ?" fermer={() => setConfirmation(false)}>
          <Text style={s.texte}>
            {voletsOuverts.length > 1 ? `${voletsOuverts.length} volets sont ouverts.` : '1 volet est ouvert.'} Vérifiez que personne n'est sur le balcon.
          </Text>
          <View style={s.ligne}>
            <Bouton titre="Annuler" onPress={() => setConfirmation(false)} />
            <Bouton titre="Fermer" fond={accent.fond} encre={accent.encre} onPress={() => {
              setConfirmation(false);
              void m.commanderGroupe(tousVolets, 'ouvert', false);
            }} />
          </View>
        </Feuille>
      )}
    </View>
  );
}
