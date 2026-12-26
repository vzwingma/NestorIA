// Traduction des refus du hub en phrases (E06-REQ-07, arch-epic « Refus traduits »).

import type { Cause } from './acces';

export const PHRASE_PERDUE = "Pas de réponse : on ne sait pas si la commande a eu effet.";

/** Ce que l'écran dit quand la maison ne répond pas (AD-20). */
export const PHRASES_CAUSE: Record<Cause, string> = {
  google_requis: "Vérifiez le Wi-Fi de la maison, ou connectez-vous avec Google pour l'accès à distance.",
  compte_inconnu: "Ce compte Google n'a pas accès à NestorIA.",
  hub_injoignable: "La maison n'est pas connectée à internet.",
  hub_a_mettre_a_jour: "Le hub doit être mis à jour pour l'accès à distance.",
  sans_reseau: 'Pas de connexion internet.',
  connexion_indisponible: 'La connexion Google ne répond pas. Réessayez dans un instant.',
  muette: "La maison n'a pas répondu à temps.",
};

/** Phrase à afficher pour une réponse non réussie à une commande ou un réglage ;
 *  null quand il n'y a rien à dire (une commande plus récente a gagné). */
export function phraseDeRefus(statut: number, motif?: string): string | null {
  if (statut === 0) return "La maison n'est pas joignable pour l'instant : rien n'a été envoyé.";
  if (statut === 409 && motif === 'remplacee') return null;
  if (statut === 403 && motif === 'role_insuffisant') return 'Votre profil ne permet pas ce réglage.';
  switch (motif) {
    case 'notifications_non_reglees':
      return 'Les notifications ne sont pas réglées sur le hub.';
    case 'envoi_refuse':
      return "Firebase a refusé l'envoi.";
    case 'trop_d_invites':
      return "Trop d'invités en cours : retirez-en un d'abord.";
    case 'trop_d_appareils':
      return "Trop de téléphones reliés : le hub n'en accepte pas plus de 20.";
    case 'horloge_non_synchronisee':
      return "Le hub n'est pas à l'heure : aucun accès ne peut être créé pour l'instant.";
    case 'alerte_resolue':
      return 'Déjà refermé.';
    case 'injoignable':
      return "L'équipement est injoignable.";
    case 'sans_accuse':
      return "L'équipement n'a pas répondu. Il est peut-être coupé.";
    case 'journal_indisponible':
      return "Le hub ne peut pas tenir son journal : rien n'a été envoyé.";
    case 'hub_injoignable':
      return "La maison n'est pas connectée à internet : rien n'a été envoyé.";
    case 'hub_a_mettre_a_jour':
    case 'hors_perimetre_distant':
      return "Cette commande n'est pas possible à distance.";
    case 'sans_reponse':
    case 'reponse_trop_grande':
      return "La maison n'a pas répondu. La commande a peut-être été exécutée.";
    case 'expiree':
      return "La commande est arrivée trop tard : elle n'a pas été exécutée.";
    case 'capacite_absente':
    case 'valeur_invalide':
      return "Le hub n'accepte pas cette commande.";
    default:
      return "La commande n'a pas abouti.";
  }
}
