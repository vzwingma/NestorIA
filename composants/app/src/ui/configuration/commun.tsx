// Briques des dessins de la configuration (E06 AD-101).
import type { ReactNode } from 'react';
import { ScrollView, StyleSheet, Text, View } from 'react-native';
import { c, phases } from '../../theme';
import { NOMS_PHASES } from '../../domaine/configuration';
import { Icone, type NomIcone, s } from '../base';

export const ICONES: Record<string, NomIcone> = {
  lumiere: 'lightbulb-outline', lumiere_switch: 'power-socket-fr', prise: 'power-socket-fr', capteur_climat: 'thermometer',
  capteur_ouverture: 'window-closed-variant', bouton: 'gesture-tap-button', volet: 'window-shutter', thermostat: 'radiator',
};
export const TYDOM = '#FFB27A';

export function Carte({ titre, note, children }: Readonly<{ titre?: string; note?: string; children: ReactNode }>) {
  return (
    <View style={k.carte}>
      {!!titre && (
        <View>
          <Text style={s.intertitre}>{titre}</Text>
          {!!note && <Text style={s.doux}>{note}</Text>}
        </View>
      )}
      {children}
    </View>
  );
}

export function Ligne({ icone, texte, couleur = c.aVenir, doux = false }: Readonly<{ icone: NomIcone; texte: string; couleur?: string; doux?: boolean }>) {
  return (
    <View style={k.ligne}>
      <Icone name={icone} size={18} color={couleur} />
      <Text style={[doux ? s.doux : s.texte, { flexShrink: 1 }]}>{texte}</Text>
    </View>
  );
}

export function Note({ icone, titre, texte }: Readonly<{ icone: NomIcone; titre: string; texte: string }>) {
  return (
    <View style={k.note}>
      <Icone name={icone} size={24} color={c.aVenir} />
      <View style={{ flex: 1 }}>
        <Text style={k.fort}>{titre}</Text>
        <Text style={s.doux}>{texte}</Text>
      </View>
    </View>
  );
}

export function Phase({ cle, suite = '' }: Readonly<{ cle: string; suite?: string }>) {
  const p = phases[cle] ?? phases.inconnue;
  return (
    <View style={[k.phase, { backgroundColor: p.fond }]}>
      <Text style={[k.fort, { color: p.encre }]}>{(NOMS_PHASES[cle] ?? cle) + suite}</Text>
    </View>
  );
}

/** Ce qui est plus large que l'écran défile dans son cadre, pas la page (AD-102). */
export function Large({ largeur, children }: Readonly<{ largeur: number; children: ReactNode }>) {
  return (
    <ScrollView horizontal contentContainerStyle={{ flexGrow: 1 }}>
      <View style={{ flex: 1, minWidth: largeur, gap: 10 }}>{children}</View>
    </ScrollView>
  );
}

export const k = StyleSheet.create({
  carte: { backgroundColor: c.bandeau, borderRadius: 20, padding: 18, gap: 14 },
  ligne: { flexDirection: 'row', alignItems: 'center', gap: 8 },
  note: { flexGrow: 1, flexBasis: 240, flexDirection: 'row', gap: 12, backgroundColor: c.surface, borderRadius: 16, padding: 14 },
  fort: { color: c.encre, fontSize: 15, fontWeight: '700' },
  phase: { borderRadius: 12, borderWidth: 1, borderColor: c.trait, paddingHorizontal: 12, paddingVertical: 8 },
  grille: { flexDirection: 'row', flexWrap: 'wrap', gap: 12 },
  rang: { flexDirection: 'row', gap: 10, alignItems: 'flex-start' },
  case: { flex: 1, minWidth: 0, gap: 6 },
  trait: { height: 1, backgroundColor: c.trait },
});
