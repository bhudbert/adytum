# Reprise du brouillon Visual Paradigm

Source analysee: `docs/architecture/documentation.vpp`

Date d'extraction: 2026-07-26

## Conclusion rapide

Le fichier `.vpp` est exploitable: c'est une base SQLite Visual Paradigm et les definitions UML (classes, associations, generalisations) sont lisibles.

Tu peux reprendre les diagrammes de classes directement dans Visual Paradigm.
Pour un ERD, la base est reutilisable mais partielle: beaucoup de classes n'ont pas encore d'attributs saisis.

## 1) Inventaire du projet

- Format: SQLite 3
- Taille: ~1.3 MB
- Tables detectees: `DIAGRAM`, `DIAGRAM_ELEMENT`, `MODEL_ELEMENT`, `PROJECT_INFO`, `PROJECT_FILE`, `TW_HISTORY`, `USER_ID_FORMAT`
- Diagrammes detectes:
  - `sanctum.note` (ClassDiagram)
  - `sanctum.card` (ClassDiagram)

## 2) Couverture par diagramme

- `sanctum.note`
  - Classes: 11
  - Associations: 3
  - Generisations (heritage): 4
  - Packages affiches: 1

- `sanctum.card`
  - Classes: 33
  - Associations: 13
  - Generisations (heritage): 17
  - Packages affiches: 2

## 3) Packages et perimetre

Arborescence observee:

- `sanctum`
  - `note`
- `fr`
  - `carfleet`
    - `backend`
      - `Keycloak`
      - `Keycloak2`
      - `Sttings2`

Remarque: le brouillon melange visiblement deux domaines (`sanctum.note` et un ancien/perimetre `carfleet/backend`).

## 4) Classes detectees

### Diagramme `sanctum.note`

`Assets`, `Audio`, `Category`, `Class`, `File`, `Notes`, `Picture`, `Shelf`, `Tag`, `Video`, `workbook`

### Diagramme `sanctum.card`

`Address2`, `Brand2`, `CarMaintenanceCompany2`, `Company2`, `CompanyVehicle2`, `CustomerCompany2`, `Document2`, `DringLicence2`, `Event2`, `GreyCard2`, `Incident2`, `Key2`, `Material2`, `MaterialType2`, `Model2`, `Person2`, `PersonalEvent2`, `PersonalVehicle2`, `PersonnalReservation2`, `Persontype2`, `RentalCompany2`, `RentalVehicle2`, `Role`, `Setting`, `SubCompany2`, `SubcompanyVehicle2`, `SucontractorCompany2`, `User2`, `VehicleDocument2`, `VehicleEvent2`, `VehicleMaintenance2`, `VehicleReservation2`, `technical-control2`

## 5) Relations recuperees (echantillon fiable)

### Associations (`sanctum.note`)

- `Shelf` <-> `workbook`
- `Notes` <-> `Assets`
- `workbook` <-> `Notes`

### Heritages (`sanctum.note`)

- `Assets` -> `File`
- `Assets` -> `Picture`
- `Assets` -> `Video`
- `Assets` -> `Audio`

### Associations (`sanctum.card`, extrait)

- `Company2` <-> `Material2`
- `Address2` <-> `Key2`
- `Person2` <-> `PersonalEvent2`
- `User2` <-> `Role`
- `works`: `Person2` <-> `Company2`

### Heritages (`sanctum.card`, extrait)

- `Company2` -> `RentalCompany2`
- `Company2` -> `CarMaintenanceCompany2`
- `Company2` -> `CustomerCompany2`
- `Company2` -> `SubCompany2`
- `Company2` -> `SucontractorCompany2`
- `Event2` -> `VehicleEvent2`
- `Event2` -> `PersonalEvent2`
- `Document2` -> `VehicleDocument2`
- `Document2` -> `DringLicence2`

## 6) Etat de preparation ERD

Beaucoup de classes ont peu ou pas d'attributs. Exemples:

- `Event2`: 5 attributs (`id`, `startFate`, `endDate`, `createdAt`, `UpdatedAt`)
- `Person2`: 3 attributs (`id`, `name`, `firstname`)
- `User2`: 3 attributs (`id`, `attribute`, `attribute2`)
- `File`: 3 attributs (`id`, `name`, `attribute`)
- `Brand2`: 3 attributs (`id`, `name`, `attribute`)
- La majorite des autres classes: 0 attribut visible dans la definition

Donc:

- Reprise **diagramme de classes**: oui, immediate
- Reprise **ERD**: oui, mais il faut completer les attributs, types, cardinalites et contraintes

## 7) Recommandation de reprise

1. Ouvrir `docs/architecture/documentation.vpp` dans Visual Paradigm.
2. Dupliquer les deux diagrammes en version "clean".
3. Isoler le domaine cible (`sanctum.note` ou `sanctum.card`) et archiver/supprimer le reste.
4. Renommer les classes suffixees `2` et corriger les fautes (`DringLicence2`, `Sttings2`, etc.).
5. Completer les attributs et cardinalites avant conversion ERD.
6. Exporter une version intermediaire en XMI/PNG/PDF pour revue.

## 8) Decision pratique

Tu peux clairement repartir de ce brouillon. Le schema est recuperable, mais il y a du nettoyage de nomenclature et de modelisation avant d'en faire un ERD propre.

