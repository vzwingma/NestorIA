import { MaterialCommunityIcons as Icone } from '@expo/vector-icons';
import { type ComponentProps, createContext, type ReactNode, useContext } from 'react';
import { Modal, Pressable, type PressableStateCallbackType, StyleSheet, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { accents, c } from '../theme';
import { useFenetre } from './fenetre';

export type NomIcone = ComponentProps<typeof Icone>['name'];
export { MaterialCommunityIcons as Icone } from '@expo/vector-icons';

/** Relief de ce qui se touche ; ce qui se lit seulement reste à plat, sans fond. */
export const relief = { borderWidth: 1, borderColor: 'rgba(255,255,255,0.28)', elevation: 4 } as const;

/** Survol (souris) ou appui ; react-native-web ajoute « hovered ». */
export const vise = (e: PressableStateCallbackType) => e.pressed || !!(e as { hovered?: boolean }).hovered;

/** Couleur du profil, pour ce qui est survolé. */
export const Accent = createContext(accents.jaune);

export function Bouton({
  titre,
  onPress,
  fond = c.controle,
  encre = c.encre,
  desactive = false,
  large = false,
  danger = false,
  serre = false,
}: Readonly<{ titre: string; onPress: () => void; fond?: string; encre?: string; desactive?: boolean; large?: boolean; danger?: boolean; serre?: boolean }>) {
  const accent = useContext(Accent);
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: desactive }}
      disabled={desactive}
      onPress={onPress}
      style={(e) => [
        s.bouton, relief, large && s.large, serre && s.serre, { backgroundColor: fond, opacity: desactive ? 0.45 : 1 }, danger && s.danger,
        // Visé, le bouton prend la couleur du profil ; un arrêt garde son rouge.
        !desactive && vise(e) && (danger ? s.survolDanger : [s.survol, { backgroundColor: accent.fond }]),
      ]}
    >
      {(e) => <Text style={[s.texteBouton, { color: !danger && !desactive && vise(e) ? accent.encre : encre }]}>{titre}</Text>}
    </Pressable>
  );
}

/** Panneau au bas de l'écran ; le retour Android le ferme. */
export function Feuille({ titre, fermer, children }: Readonly<{ titre: string; fermer: () => void; children: ReactNode }>) {
  // Les boutons de navigation d'Android recouvrent le bas de l'écran.
  const marge = useSafeAreaInsets();
  const { width } = useFenetre();
  return (
    <Modal transparent animationType="slide" onRequestClose={fermer}>
      <View style={s.fenetre}>
        {/* Le voile est derrière le panneau : il couvre aussi les côtés quand l'écran est large. */}
        <Pressable accessibilityLabel="Fermer le panneau" style={s.voile} onPress={fermer} />
        <View style={[s.feuille, { maxWidth: Math.min(560, width), paddingBottom: 24 + marge.bottom }]}>
          <Text style={s.titreFeuille}>{titre}</Text>
          {children}
        </View>
      </View>
    </Modal>
  );
}

export const s = StyleSheet.create({
  bouton: { minHeight: 48, borderRadius: 14, paddingHorizontal: 16, alignItems: 'center', justifyContent: 'center' },
  large: { flex: 1 },
  /** Trois boutons de front sur un téléphone. */
  serre: { paddingHorizontal: 4 },
  survol: { borderColor: c.blanc, elevation: 8 },
  danger: { borderColor: c.panneTrait },
  survolDanger: { backgroundColor: c.horsLigne, borderColor: c.panneIcone },
  texteBouton: { fontSize: 15, fontWeight: '700', textAlign: 'center' },
  fenetre: { flex: 1, justifyContent: 'flex-end' },
  voile: { ...StyleSheet.absoluteFill, backgroundColor: 'rgba(0,0,0,0.55)' },
  feuille: { backgroundColor: c.bandeau, borderTopLeftRadius: 22, borderTopRightRadius: 22, padding: 24, gap: 14, width: '100%', alignSelf: 'center' },
  titreFeuille: { color: c.encre, fontSize: 22, fontWeight: '700' },
  texte: { color: c.encre, fontSize: 15 },
  doux: { color: c.encreDouce, fontSize: 14 },
  section: { color: c.encre, fontSize: 18, fontWeight: '700' },
  /** Titre d'un bloc, en couleur pour le détacher du contenu. */
  intertitre: { color: c.encre, fontSize: 16, fontWeight: '700' },
  rubrique: { color: c.aVenir, fontSize: 19, fontWeight: '700' },
  titre: { color: c.encre, fontSize: 27, fontWeight: '700' },
  carte: { backgroundColor: c.surface, borderRadius: 20, padding: 14, gap: 10 },
  /** Une carte prend la hauteur de sa voisine, son dernier bouton reste en bas. */
  remplit: { flexGrow: 1 },
  enBas: { marginTop: 'auto' },
  ligne: { flexDirection: 'row', gap: 8, alignItems: 'center', flexWrap: 'wrap' },
  ecran: { padding: 16, gap: 14 },
});
