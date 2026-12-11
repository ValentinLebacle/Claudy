# Idées de plugins et de fonctions (non codées)

Réserve d'idées notées au fil du projet. Rien ici n'est décidé ni développé : une
idée retenue devient un ADR dans [DECISIONS.md](DECISIONS.md) au moment de la coder.

---

## Plugin « mode Gen Z »

Idées de l'utilisateur (2026-12-11). Des clins d'œil courts, comme le déguisement
incognito (ADR-033) : quelques secondes, pas un affichage permanent.

| Déclencheur | Réaction de Claudy |
|---|---|
| Un message très long tapé au clavier depuis un moment | Affiche « BOOOORING » |
| Les lettres q, u, o, i tapées d'affilée (« quoi ») | Affiche « FEUR » |
| « 67 » tapé au clavier, ou batterie à 67 % | Claudy fait un « 67 » |

Points à régler avant de le coder :

- **Clavier et confidentialité** : il faut écouter le clavier de tout le PC (crochet
  clavier Windows). Le plugin ne doit garder que le strict nécessaire en mémoire
  (les 4 derniers caractères, une durée de frappe continue), ne rien enregistrer ni
  journaliser, ne rien envoyer, et ignorer les champs de mot de passe si c'est
  détectable. À écrire noir sur blanc dans l'ADR.
- **« Message trop long »** : à définir. Par exemple, frappe presque continue
  pendant plus de N secondes ou plus de N caractères sans pause.
- **Batterie** : seulement sur un PC portable. Sur un fixe, pas de batterie, ce
  déclencheur est sans effet.
- **Rendu du « 67 »** : texte, animation dédiée (le geste « six-seven »), ou les deux.
  À dessiner.
- **Fréquence** : un délai minimum entre deux clins d'œil, pour ne pas lasser.

## Plugin rendez-vous (Teams, calendrier)

Classique à prévoir : une notification avant une réunion Teams ou un rendez-vous
du calendrier, le bouton ouvrant la réunion (lien Teams) ou l'événement.

Points à régler : la source (Outlook / Microsoft 365, Google Agenda), le délai
d'avance (5 min ?), la connexion au compte (autorisation, jeton gardé où ?).

## Mode « sortie d'usine » et premier réveil

Idée de l'utilisateur (2026-12-11), précisée en conversation. Pas encore codée.

**Ce que veut l'utilisateur**

- Une combinaison de touches remet Claudy en mode « sortie d'usine », pour l'offrir
  ou le préparer avant de le donner.
- Le nouvel utilisateur le branche : Claudy **dort**, sans aucun message à l'écran
  (pas de « appuie sur moi »).
- Au premier appui sur le bouton, il « spawn » : réveil d'un coup, **trop content,
  impatient**, avec une animation d'initialisation spéciale, jouée une seule fois.
- Plus tard peut-être : un micro-dialogue pour personnaliser un prénom.

**Ce qui a été vérifié ou décidé en conversation**

- **Marche sans PC** : l'utilisateur prépare Claudy branché à son PC, le débranche,
  et le premier allumage peut se faire sur une batterie externe ou un chargeur.
  C'est possible si l'état « sortie d'usine » est gardé dans la **mémoire flash** de
  la carte (NVS, bibliothèque `Preferences` de l'ESP32) : il survit à la coupure de
  courant et aux mises à jour du firmware. L'animation est dans le firmware, donc
  aucun PC n'est nécessaire.
- **Déclencheur** : côté PC, puisque Claudy est branché au PC pour le préparer.
  Piste : un raccourci clavier global dans l'app Claudy (par exemple
  Ctrl+Alt+Maj+F, `RegisterHotKey` sur la fenêtre cachée de `syswatch`), et un
  bouton « Sortie d'usine » dans le simulateur pour les tests. L'app envoie une
  commande `FACTORY` à la carte (`FACTORY off` pour annuler).
- **Pas de combinaison au démarrage sur la carte** : le bouton BOOT (GPIO 9) tenu à
  la mise sous tension fait passer l'ESP32-C3 en mode téléversement.

**Piste de conception (firmware)**

- `FACTORY` : la carte écrit l'état en flash, répond `OK FACTORY` et s'endort tout de
  suite, pour qu'on voie que c'est pris en compte.
- Au démarrage, état présent : il reste endormi, sans la séquence de réveil
  habituelle. Les ordres `MOOD` du PC sont mémorisés mais ne le réveillent pas, et
  aucune note ne s'affiche : il est « dans sa boîte ».
- Premier appui : réveil immédiat, sans bâillement, puis l'animation spéciale.
  Idées pour l'animation :
  - les yeux s'ouvrent d'un coup, sourcils levés ;
  - grand sourire ;
  - regards rapides à gauche et à droite, il découvre tout ;
  - petits sauts (flottement rapide et marqué) ;
  - des étincelles autour de la tête (nouvel accessoire, petites croix) ;
  - yeux plissés de bonheur, puis retour au calme.
- L'état est effacé **à la fin** de l'animation, pas à l'appui : si le courant est
  coupé en plein milieu, le premier réveil se rejoue au prochain démarrage.
- À voir : informer le PC (champ dans `HELLO` ou `STATUS`) pour qu'il sache que
  Claudy attend son premier réveil.

**À tester le moment venu** : certaines batteries externes se coupent seules quand
l'appareil consomme très peu (Claudy : environ 50 à 100 mA avec l'écran). Rien ne
serait perdu, puisque l'état n'est effacé qu'après l'animation, mais il faudra
vérifier avec la batterie utilisée.

## Autres idées en attente

- **Animations fournies par les plugins** : direction retenue, voir l'ADR-034 (mode hybride).
  Les plugins « Gen Z » et rendez-vous en seraient les premiers utilisateurs naturels.

- **Humeur « seul »** (2026-12-11) : sans aucun message du PC pendant environ 15 s
  (PC éteint, planté, app fermée), la carte prend d'elle-même une humeur « seul »
  (s'endort ou reste en chill) au lieu de garder la dernière humeur, par exemple la
  surveillance. Elle reprend l'humeur envoyée par le PC dès son retour.
- **Plugin Grafana** : alerte critique → animation d'alerte, bouton → tableau de bord
  (déjà prévu dans le concept de départ ; correspondance des champs décrite dans l'ADR-026).
