// Un réglage terminé, une seule commande (E06 AD-52).

export class Envoi {
  private attente: ReturnType<typeof setTimeout> | null = null;
  private choisie: number | null = null;
  private prete = false;
  private enCours = false;

  private readonly envoyer: (v: number) => Promise<unknown>;
  private readonly montrer: (v: number | null) => void;
  private readonly delai: number;

  /** « montrer » : valeur sans réponse du hub ; null quand tout est parti. */
  constructor(envoyer: (v: number) => Promise<unknown>, montrer: (v: number | null) => void, delai = 1000) {
    this.envoyer = envoyer;
    this.montrer = montrer;
    this.delai = delai;
  }

  /** « tout de suite » : doigt levé ou hors gel ; sinon après le dernier appui. */
  choisir(valeur: number, toutDeSuite = false) {
    this.arreter();
    this.choisie = valeur;
    this.prete = false;
    this.montrer(valeur);
    if (toutDeSuite) this.partir();
    else this.attente = setTimeout(() => this.partir(), this.delai);
  }

  /** Pendant le geste : affiché, pas envoyé. */
  viser(valeur: number) {
    this.arreter();
    this.choisie = valeur;
    this.prete = false;
    this.montrer(valeur);
  }

  /** Geste interrompu par le système : rien ne part. */
  annuler() {
    this.arreter();
    this.choisie = null;
    this.montrer(null);
  }

  /** En quittant l'onglet ou l'application, la valeur affichée part. */
  vider() {
    if (this.choisie !== null) this.partir();
  }

  private arreter() {
    if (this.attente) clearTimeout(this.attente);
    this.attente = null;
  }

  private partir() {
    this.arreter();
    this.prete = true;
    if (!this.enCours) void this.suivre();
  }

  private async suivre() {
    this.enCours = true;
    let dernier: number | null = null;
    try {
      while (this.prete && this.choisie !== null) {
        const v: number = this.choisie;
        this.choisie = null;
        this.prete = false;
        dernier = v;
        this.montrer(v);
        await this.envoyer(v);
      }
    } finally {
      this.enCours = false;
      // Une valeur choisie pendant l'envoi reste affichée jusqu'à son départ.
      if (dernier !== null) this.montrer(this.choisie);
    }
  }
}
