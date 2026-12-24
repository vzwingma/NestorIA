// La version web et la tablette ne reçoivent pas de notifications (E06 AD-47).
// Les parcours de test posent un téléphone simulé dans la page.
import type { Permission } from '../domaine/notifications';
import type { Appui } from './telephone';

export type { Appui } from './telephone';

interface Simule {
  permission: Permission;
  adresse: string;
}

const simule = () => (globalThis as { nestorIaTelephone?: Simule }).nestorIaTelephone;

export const disponible = !!simule();
export const identifiant = () => crypto.randomUUID();
export const permission = () => Promise.resolve<Permission>(simule()?.permission ?? 'refusee');
export const demander = permission;
export const adresse = () => Promise.resolve(simule()?.adresse ?? null);
export const surAdresse = (_f: (adresse: string) => void) => () => {};
export const surAppui = (_f: (a: Appui) => void) => () => {};
export const reglerLeCanal = (_canal: string) => Promise.resolve();
