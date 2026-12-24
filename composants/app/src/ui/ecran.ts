// Web et tablette en paysage ; le téléphone, même couché, reste sur une colonne.
export const ecranLarge = ({ width, height }: { width: number; height: number }) => width >= 900 && width > height;
