// Adresse de retour de la page de connexion Google : rien à montrer.
import { Redirect } from 'expo-router';

export default function RetourDeConnexion() {
  return <Redirect href="/" />;
}
