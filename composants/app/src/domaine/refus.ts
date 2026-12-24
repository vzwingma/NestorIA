// Traduction des refus du hub en phrases (E06-REQ-07, arch-epic « Refus traduits »).

export const PHRASE_PERDUE = "Pas de réponse : on ne sait pas si la commande a eu effet.";

/** Phrase à afficher pour une réponse non réussie à une commande ou un réglage ;
 *  null quand il n'y a rien à dire (une commande plus récente a gagné). */
export function phraseDeRefus(statut: number, motif?: string): string | null {
  if (statut === 409 && motif === 'remplacee') return null;
  if (statut === 403 && motif === 'role_insuffisant') return 'Ce compte ne peut pas changer ce réglage.';
  switch (motif) {
    case 'injoignable':
      return "L'équipement est injoignable.";
    case 'sans_accuse':
      return "L'équipement n'a pas répondu. Il est peut-être coupé.";
    case 'journal_indisponible':
      return "Le hub ne peut pas tenir son journal : rien n'a été envoyé.";
    case 'capacite_absente':
    case 'valeur_invalide':
      return "Le hub n'accepte pas cette commande.";
    default:
      return "La commande n'a pas abouti.";
  }
}
