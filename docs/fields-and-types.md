# Compendium & Rules: fields and types

There are 12 tables: 3 hold each character's base data and 9 hold the official catalog, which is read-only. Progress, inventory and monsters live in the Campaign microservice.

## Types

| Type      | Meaning              | Example                       |
| --------- | -------------------- | ----------------------------- |
| `string`  | Text                 | `"Borin"`                     |
| `int`     | Integer              | `13`                          |
| `decimal` | Decimal number       | `0.5`                         |
| `bool`    | True or false        | `true`                        |
| `object`  | Group of fields      | `{ "Normal": 20, "Max": 60 }` |
| `type[]`  | List of that type    | `["simple", "martial"]`       |
| `type?`   | May be `null`        | `null`                        |

**PK** is the table's key. **→** marks which table a field points to. Catalog IDs are the English name, lowercase and hyphenated: `fire-bolt`, `chain-mail`.

## Character data

The three tables share `CharacterID` and store the character at level 1. When the character joins a campaign, whatever can change during play is copied, and from then on only the copy changes.

### Characters

| Field               | Type       | Stores                                                                                                                         | Example                                                                         |
| ------------------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------- |
| `CharacterID`       | `string`   | PK                                                                                                                             | `"pj_001"`                                                                      |
| `UserID`            | `string`   | User who owns the character                                                                                                    | `"user_001"`                                                                    |
| `Name`              | `string`   | Display name                                                                                                                   | `"Borin Martillogris"`                                                          |
| `Lore`              | `string`   | Character backstory                                                                                                            | `"Defendió el paso de su clan…"`                                                |
| `Class`             | `string`   | → Classes.ID                                                                                                                   | `"fighter"`                                                                     |
| `Species`           | `string`   | → Species.ID                                                                                                                   | `"dwarf"`                                                                       |
| `Lineage`           | `string?`  | → Species.Lineages; `null` if the species has none                                                                             | `null`                                                                          |
| `Spells`            | `object[]` | → Spells.SpellName, and whether it is prepared: `{ "ID": "sleep", "Prepared": true }`; empty if the character doesn't cast     | `[]`                                                                            |
| `AdditionalActions` | `object[]` | The character's own actions, in the Action format; the backend builds the rest from weapons, spells, traits and StandardActions | `[{ "Name": "…", "Kind": "action", "Damage": [], "Description": "…" }]`         |
| `Languages`         | `string[]` | Languages spoken                                                                                                               | `["common", "dwarvish"]`                                                        |
| `Background`        | `string`   | → Backgrounds.ID                                                                                                               | `"soldier"`                                                                     |
| `Features`          | `object[]` | Features the character has, where each comes from and what was chosen                                                          | `[{ "Source": "class", "ID": "fighting-style", "Choice": ["defense"] }]`        |

### BaseStats

| Field          | Type       | Stores                                                                         | Example                                                    |
| -------------- | ---------- | ------------------------------------------------------------------------------ | ---------------------------------------------------------- |
| `CharacterID`  | `string`   | PK, → Characters                                                               | `"pj_001"`                                                 |
| `Strength`     | `int`      | Strength, with the background bonus already added                              | `17`                                                       |
| `Dexterity`    | `int`      | Dexterity, same                                                                | `13`                                                       |
| `Constitution` | `int`      | Constitution, same                                                             | `15`                                                       |
| `Intelligence` | `int`      | Intelligence, same                                                             | `8`                                                        |
| `Wisdom`       | `int`      | Wisdom, same                                                                   | `12`                                                       |
| `Charisma`     | `int`      | Charisma, same                                                                 | `10`                                                       |
| `Speed`        | `int`      | Speed in feet                                                                  | `30`                                                       |
| `Health`       | `int`      | Max HP at level 1                                                              | `13`                                                       |
| `Skills`       | `string[]` | Proficient skills                                                              | `["athletics", "intimidation", "perception", "survival"]` |
| `SavingThrows` | `string[]` | Proficient saving throws                                                       | `["strength", "constitution"]`                             |
| `ArmorProf`    | `string[]` | Armor categories the character can use                                         | `["light", "medium", "heavy", "shield"]`                   |
| `WeaponProf`   | `string[]` | Weapon categories the character can use, plus specific weapons from the species | `["simple", "martial"]`                                    |
| `ToolProf`     | `string[]` | → Items.ID; tools the character can use, such as `musical-instrument`; empty if none | `[]`                                                  |

The modifier and the proficiency bonus are not stored: the first is `floor((stat - 10) / 2)` and the second depends on level.

### BaseGear

| Field         | Type       | Stores                                   | Example                                     |
| ------------- | ---------- | ---------------------------------------- | ------------------------------------------- |
| `CharacterID` | `string`   | PK, → Characters                         | `"pj_001"`                                  |
| `Armor`       | `string[]` | → Armors.ID; includes the shield         | `["chain-mail"]`                            |
| `Weapons`     | `object[]` | → Weapons.ID, with quantity              | `[{ "ID": "javelin", "Quantity": 8 }]`      |
| `Items`       | `object[]` | → Items.ID, with quantity                | `[{ "ID": "healers-kit", "Quantity": 1 }]`  |
| `Gold`        | `int`      | Starting gold, in gold pieces            | `18`                                        |

## Catalog: spells and equipment

### Spells

| Field             | Type       | Stores                                                                                                   | Example                                                                                   |
| ----------------- | ---------- | -------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `SpellName`       | `string`   | PK                                                                                                       | `"thunderwave"`                                                                           |
| `Name`            | `string`   | Display name                                                                                             | `"Onda atronadora"`                                                                       |
| `Level`           | `int`      | 0 to 9; 0 is a cantrip                                                                                   | `1`                                                                                       |
| `Damage`          | `object[]` | Damage, one entry per type, with the flat value included; if it heals, the type is `healing`. Empty if it neither damages nor heals | `[{ "DiceDmg": "2d8", "DmgType": ["thunder"] }]`                |
| `AddsModifier`    | `bool`     | Whether it adds the spellcasting ability modifier, like Cure Wounds                                      | `false`                                                                                   |
| `Attacks`         | `int`      | How many rays or projectiles it fires; each deals the full `Damage`. Almost always 1                     | `1`                                                                                       |
| `Classes`         | `string[]` | → Classes.ID; classes that can choose it                                                                 | `["bard", "wizard"]`                                                                      |
| `Range`           | `string`   | Distance in feet, `self` or `touch`                                                                      | `"self"`                                                                                  |
| `Duration`        | `string`   | How long it lasts                                                                                        | `"instantaneous"`                                                                         |
| `Concentration`   | `bool`     | Whether it requires concentration                                                                        | `false`                                                                                   |
| `Description`     | `string`   | Effect text                                                                                              | `"Onda que empuja…"`                                                                      |
| `CastingTime`     | `string`   | Casting time                                                                                             | `"action"`                                                                                |
| `AreaOfEffect`    | `object?`  | Shape and size in feet; `null` if it has no area                                                         | `{ "Shape": "cube", "Size": 15 }`                                                         |
| `Somatic`         | `bool`     | Whether it requires gestures                                                                             | `true`                                                                                    |
| `Verbal`          | `bool`     | Whether it requires speech                                                                               | `true`                                                                                    |
| `AutomaticEffect` | `bool`     | Whether it works without an attack roll or saving throw                                                  | `false`                                                                                   |
| `SavingThrow`     | `string?`  | Ability the target saves with                                                                            | `"constitution"`                                                                          |
| `Scaling`         | `object?`  | How it improves; `null` if it doesn't                                                                    | `{ "Type": "slot-level", "Damage": [{ "DiceDmg": "1d8", "DmgType": ["thunder"] }], "Attacks": 0 }` |

If `AutomaticEffect` is `false` and `SavingThrow` is `null`, the spell uses an attack roll.

The damages in the `Damage` list add up. If a damage entry has several types in `DmgType`, the player picks one, and that choice also applies to `Scaling`. Chromatic Orb has `[{ "DiceDmg": "3d8", "DmgType": ["acid", "cold", "fire", "lightning", "poison", "thunder"] }]`.

`Scaling` has two forms. With `slot-level`, it adds the dice for each extra slot level. With `character-level`, it adds them on reaching certain levels: `{ "Type": "character-level", "Damage": [{ "DiceDmg": "1d10", "DmgType": ["fire"] }], "Attacks": 0, "Levels": [5, 11, 17] }`.

If a spell fires several rays, each one has its own attack roll, unless the spell is automatic, like Magic Missile. Scorching Ray fires 3 rays of 2d6: it has `3` in `Attacks` and `"2d6"` as the die. In `Scaling`, `Attacks` says how many rays are added. Eldritch Blast adds one at levels 5, 11 and 17: `{ "Type": "character-level", "Damage": [], "Attacks": 1, "Levels": [5, 11, 17] }`.

### Weapons

| Field         | Type       | Stores                                                                 | Example                                          |
| ------------- | ---------- | ---------------------------------------------------------------------- | ------------------------------------------------ |
| `ID`          | `string`   | PK                                                                     | `"longsword"`                                    |
| `Name`        | `string`   | Display name                                                           | `"Espada larga"`                                 |
| `Damage`      | `object[]` | Damage, one entry per type, without the character's modifier          | `[{ "DiceDmg": "1d8", "DmgType": ["slashing"] }]` |
| `AttackBonus` | `int`      | Magic bonus to hit; 0 if none                                          | `0`                                              |
| `Category`    | `string`   | Simple or martial; compared against `WeaponProf`                       | `"martial"`                                      |
| `Properties`  | `object[]` | Properties, with their extra value if they have one                    | `[{ "Name": "versatile", "Value": "1d10" }]`     |
| `Classes`     | `string[]` | → Classes.ID; to filter by class                                       | `["fighter", "paladin"]`                         |
| `Range`       | `object?`  | Reach in feet when thrown or fired, split into `Normal` and `Max`; `null` if not applicable | `null`                      |
| `Weight`      | `decimal`  | Weight in pounds                                                       | `3`                                              |
| `Cost`        | `decimal`  | Cost in gold pieces                                                    | `15`                                             |

In `Damage`, the first entry is the main damage: the modifier is added to it, and it is the one `versatile` changes. A flame longsword has two: `[{ "DiceDmg": "1d8", "DmgType": ["slashing"] }, { "DiceDmg": "1d6", "DmgType": ["fire"] }]`. A +1 longsword has `"1d8+1"` as the die and `1` in `AttackBonus`.

`Value` holds the two-handed die for `versatile` and the ammunition type for `ammunition`. For every other property it is `null`.

### Armors

| Field          | Type       | Stores                                                       | Example                     |
| -------------- | ---------- | ------------------------------------------------------------ | --------------------------- |
| `ID`           | `string`   | PK                                                           | `"chain-mail"`              |
| `Name`         | `string`   | Display name                                                 | `"Cota de malla"`           |
| `AC`           | `int`      | Base AC; for the shield, what it adds                        | `16`                        |
| `Classes`      | `string[]` | → Classes.ID; to filter by class                             | `["fighter", "paladin"]`    |
| `SideEffects`  | `string[]` | Negative effects; empty if none                              | `["stealth-disadvantage"]`  |
| `Category`     | `string`   | Compared against `ArmorProf`                                 | `"heavy"`                   |
| `AddsDex`      | `bool`     | Whether it adds the Dexterity modifier                       | `false`                     |
| `MaxDex`       | `int?`     | Cap on that modifier; `null` if there is no cap or it doesn't add it | `null`              |
| `MinStrength`  | `int?`     | Minimum Strength; `null` if not required                     | `13`                        |
| `Weight`       | `decimal`  | Weight in pounds                                             | `55`                        |
| `Cost`         | `decimal`  | Cost in gold pieces                                          | `75`                        |

### Items

| Field       | Type       | Stores                                                                                        | Example                                                        |
| ----------- | ---------- | --------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `ID`        | `string`   | PK                                                                                            | `"potion-of-healing"`                                          |
| `Name`      | `string`   | Display name                                                                                  | `"Poción de curación"`                                         |
| `Type`      | `string`   | Kind of item                                                                                  | `"consumable"`                                                 |
| `Weight`    | `decimal`  | Weight in pounds                                                                              | `0.5`                                                          |
| `Cost`      | `decimal`  | Cost in gold pieces                                                                           | `50`                                                           |
| `Effect`    | `object?`  | Damage or healing on use, with the same `Damage` list as spells; `null` if it neither damages nor heals | `{ "Damage": [{ "DiceDmg": "2d4+2", "DmgType": ["healing"] }] }` |
| `Modifiers` | `object[]` | How it changes actions while equipped; empty if it changes none                               | `[]`                                                           |

## Catalog: classes, backgrounds, feats, species and actions

### Classes

| Field               | Type       | Stores                                                                         | Example                                         |
| ------------------- | ---------- | ------------------------------------------------------------------------------ | ----------------------------------------------- |
| `ID`                | `string`   | PK                                                                             | `"wizard"`                                      |
| `Name`              | `string`   | Display name                                                                   | `"Mago"`                                        |
| `HitDie`            | `string`   | Hit die, used to compute HP                                                    | `"d6"`                                          |
| `SavingThrows`      | `string[]` | Saving throws granted by the class                                             | `["intelligence", "wisdom"]`                    |
| `ArmorProf`         | `string[]` | Armor categories; empty if none                                                | `[]`                                            |
| `WeaponProf`        | `string[]` | Weapon categories                                                              | `["simple"]`                                    |
| `ToolProf`          | `string[]` | → Items.ID; tools granted by the class, such as `thieves-tools`; empty if none | `[]`                                            |
| `SkillOptions`      | `object`   | How many skills the player picks and from which                                | `{ "Choose": 2, "From": ["arcana", "history"] }` |
| `Subclasses`        | `object[]` | Subclasses, with their features by level and the spells they grant             | `[{ "ID": "evoker", "Name": "Evocador" }]`      |
| `FeaturesByLevel`   | `object[]` | Features gained at each level                                                  | `[{ "Level": 1, "ID": "arcane-recovery" }]`     |
| `StartingGear`      | `object[]` | Starting equipment options; one is chosen                                      | `[{ "Option": "B", "Gold": 55 }]`               |
| `SpellAbility`      | `string?`  | Spellcasting ability; `null` if the class doesn't cast                         | `"intelligence"`                                |
| `SpellSlotsByLevel` | `object?`  | Spell slots per class level; `null` if the class doesn't cast                  | `{ "1": [2], "2": [3], "3": [4, 2] }`           |
| `CantripsByLevel`   | `object?`  | How many cantrips are known; `null` if none                                    | `{ "1": 3, "4": 4, "10": 5 }`                   |
| `PreparedByLevel`   | `object?`  | How many spells are prepared, not counting cantrips; `null` if the class doesn't cast | `{ "1": 4, "2": 5, "3": 6 }`            |

In `SpellSlotsByLevel`, `"3": [4, 2]` means that at level 3 there are 4 level-1 slots and 2 level-2 slots. In `CantripsByLevel` and `PreparedByLevel`, each number applies from that level up to the next one in the list: `"4": 4` means 4 cantrips from level 4 through 9. Spent slots are recovered with a long rest; the Warlock's are also recovered with a short rest.

### Backgrounds

| Field            | Type       | Stores                                                                                  | Example                                         |
| ---------------- | ---------- | --------------------------------------------------------------------------------------- | ----------------------------------------------- |
| `ID`             | `string`   | PK                                                                                      | `"soldier"`                                     |
| `Name`           | `string`   | Display name                                                                            | `"Soldado"`                                     |
| `AbilityOptions` | `string[]` | The 3 abilities that can be improved                                                    | `["strength", "dexterity", "constitution"]`     |
| `Feat`           | `string`   | → Feats.FeatName; feat granted                                                          | `"savage-attacker"`                             |
| `Skills`         | `string[]` | The 2 skills granted                                                                    | `["athletics", "intimidation"]`                 |
| `Tool`           | `string?`  | → Items.ID; tool granted, such as `musical-instrument`; `null` if none                  | `null`                                          |
| `StartingGear`   | `object[]` | Starting equipment options; one is chosen                                               | `[{ "Option": "B", "Gold": 50 }]`               |

The player distributes +2 and +1 between two of the `AbilityOptions`, or +1 to all three.

### Feats

| Field          | Type       | Stores                                                      | Example                                   |
| -------------- | ---------- | ----------------------------------------------------------- | ----------------------------------------- |
| `FeatName`     | `string`   | PK                                                          | `"savage-attacker"`                       |
| `Name`         | `string`   | Display name                                                | `"Atacante salvaje"`                      |
| `Description`  | `string`   | What the feat does                                          | `"Una vez por turno, tirás dos veces el daño…"` |
| `Category`     | `string`   | Feat group; defines when it can be chosen                   | `"origin"`                                |
| `UsesByLevel`  | `object?`  | How many times it can be used; `null` if unlimited          | `null`                                    |
| `Recovery`     | `string?`  | Which rest recovers the uses; `null` if unlimited           | `null`                                    |
| `Modifiers`    | `object[]` | How it changes the character's actions; empty if it changes none | `[]`                                 |

`origin` feats come from the background, `general` feats are chosen from level 4, `fighting-style` feats are granted by combat classes, and `epic-boon` feats arrive at level 19. Lucky can be used as many times as the proficiency bonus: it has `{ "1": "proficiency" }` in `UsesByLevel` and `"long-rest"` in `Recovery`.

### Species

| Field              | Type       | Stores                                                                                    | Example                                                      |
| ------------------ | ---------- | ----------------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| `ID`               | `string`   | PK                                                                                        | `"elf"`                                                      |
| `Name`             | `string`   | Display name                                                                              | `"Elfo"`                                                     |
| `Size`             | `string[]` | Possible sizes; some species choose                                                       | `["medium"]`                                                 |
| `Speed`            | `int`      | Speed in feet                                                                             | `30`                                                         |
| `Traits`           | `object[]` | Species traits                                                                            | `[{ "ID": "darkvision", "Name": "Visión en la oscuridad" }]` |
| `Lineages`         | `object[]` | Lineages or subraces; empty if none                                                       | `[{ "ID": "high-elf", "Name": "Alto elfo" }]`                |
| `Resistances`      | `string[]` | Damage types taken at half, like `poison` for the Dwarf; empty if none                    | `["poison"]`                                                 |
| `WeaponProf`       | `string[]` | → Weapons.ID; specific weapons it can use, like `battleaxe` for the Dwarf; empty if none  | `["battleaxe", "handaxe", "light-hammer", "warhammer"]`      |
| `AdditionalSpells` | `object[]` | Spells added on reaching a certain level, like `thaumaturgy` for the Tiefling; empty if none | `[{ "Level": 1, "Spells": ["thaumaturgy"] }]`             |

`Resistances`, `WeaponProf` and `AdditionalSpells` also exist on each lineage, because they are often granted by the lineage rather than the species: the Tiefling's infernal legacy grants resistance to `fire` and adds `fire-bolt` at level 1, `hellish-rebuke` at 3 and `darkness` at 5. The character gets what its species grants plus what its lineage grants.

When the character is created, the weapons are added to `WeaponProf` in BaseStats and the level-1 spells to `Spells` in Characters, even if the class doesn't cast. Higher-level ones are added in the campaign when leveling up. Resistances are computed, not stored.

### StandardActions

The actions every character has, regardless of class or equipment. The backend adds them to everyone's action list.

| Field         | Type     | Stores                              | Example                                                     |
| ------------- | -------- | ----------------------------------- | ----------------------------------------------------------- |
| `ID`          | `string` | PK                                  | `"dodge"`                                                   |
| `Name`        | `string` | Display name                        | `"Esquivar"`                                                |
| `Kind`        | `string` | Action, bonus action or reaction    | `"action"`                                                  |
| `Description` | `string` | What it does                        | `"Hasta tu próximo turno, los ataques contra vos tienen desventaja…"` |

They are `dash`, `disengage`, `dodge`, `help`, `hide`, `influence`, `ready`, `search`, `study` and `utilize`. Attacking and casting spells are not included: each equipped weapon and each spell is an action of its own. The backend builds the unarmed strike as one more weapon: the character is always proficient, and it deals 1 plus the Strength modifier.

## Nested objects

| Object               | Fields                                                                                                                                                                  |
| -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `FeaturesByLevel[]`  | `Level: int`, `ID: string`, `Name: string`, `Description: string`, `Choose: int?`, `Options: string[]`, `UsesByLevel: object?`, `Recovery: string?`, `Action: object?`, `Modifiers: object[]` |
| `Subclasses[]`       | `ID: string`, `Name: string`, `FeaturesByLevel: object[]`, `SpellsGranted: object[]`                                                                                     |
| `SpellsGranted[]`    | `Level: int`, `Spells: string[]` (→ Spells.SpellName)                                                                                                                    |
| `AdditionalSpells[]` | Same as `SpellsGranted[]`: `Level: int`, `Spells: string[]` (→ Spells.SpellName)                                                                                         |
| `StartingGear[]`     | `Option: string`, `Armor: string[]`, `Weapons: object[]`, `Items: object[]`, `Gold: int`                                                                                 |
| `Traits[]`           | `ID: string`, `Name: string`, `Description: string`, `Choose: int?`, `Options: string[]`, `UsesByLevel: object?`, `Recovery: string?`, `Action: object?`, `Modifiers: object[]` |
| `Lineages[]`         | `ID: string`, `Name: string`, `Traits: object[]`, `Resistances: string[]`, `WeaponProf: string[]`, `AdditionalSpells: object[]`                                          |
| `Damage[]`           | `DiceDmg: string`, `DmgType: string[]`                                                                                                                                  |
| `Action`             | `Name: string`, `Kind: string`, `AttackBonus: int?`, `Range: object?`, `AreaOfEffect: object?`, `SavingThrow: object?`, `Damage: object[]`, `Recharge: string?`, `Description: string` |
| `Modifiers[]`        | `Applies: object`, `AttackBonus: int`, `DamageBonus: int`, `ExtraDamage: object[]`, `Advantage: bool`                                                                    |
| `Applies`            | `Kind: string`, `Range: string?`, `Property: string?`                                                                                                                    |

`UsesByLevel` says how many times the feature or feat can be used, and `Recovery` which rest recovers the uses. Both are `null` if there is no limit. The Fighter's Second Wind has `{ "1": 2, "4": 3, "10": 4 }`: 2 uses from level 1, 3 from level 4 and 4 from level 10.

If the uses depend on a bonus, the value is `"proficiency"` or the ability instead of a number, like `{ "1": "charisma" }`; there is always at least 1 use.

`Action` is the single action format. It is used by features that are used as an action, like Second Wind, by characters' `AdditionalActions` and by monster actions in Campaign. `Range` is `{ "Normal": 5, "Max": null }` and `SavingThrow` is `{ "Ability": "dexterity", "DC": 15 }`. In features and `AdditionalActions`, `AttackBonus` and `Damage` are used as-is; uses still come from `UsesByLevel`.

`Modifiers` says how a feature, feat or item changes actions. `Applies` picks which ones: `Kind` says whether they are weapon or spell actions, `Range` whether melee or ranged, and `Property` requires a weapon property; `null` means any. `AttackBonus` and `DamageBonus` are added to the attack and the main damage, `ExtraDamage` adds damage in the `Damage[]` format and `Advantage` grants advantage on the attack. Anything that doesn't fit these fields goes in `Description`.

Archery has `[{ "Applies": { "Kind": "weapon", "Range": "ranged", "Property": null }, "AttackBonus": 2, "DamageBonus": 0, "ExtraDamage": [], "Advantage": false }]`.

The character's actions are not stored: the backend builds them from these pieces on every request, as Campaign explains in "How actions are built".

## Allowed values

These fields only accept the values in their list.

| List                      | Used in                                                      | Values                                                                                                                                                                                       |
| ------------------------- | ------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Abilities                 | `SavingThrows`, `Spells.SavingThrow`, `SpellAbility`, `AbilityOptions` | `strength`, `dexterity`, `constitution`, `intelligence`, `wisdom`, `charisma`                                                                                                 |
| Skills                    | `Skills`, `SkillOptions.From`                                | `acrobatics`, `animal-handling`, `arcana`, `athletics`, `deception`, `history`, `insight`, `intimidation`, `investigation`, `medicine`, `nature`, `perception`, `performance`, `persuasion`, `religion`, `sleight-of-hand`, `stealth`, `survival` |
| Weapon categories         | `Weapons.Category`, `WeaponProf`                             | `simple`, `martial`; only in `WeaponProf`: `martial-light`, `martial-finesse`                                                                                                                |
| Armor categories          | `Armors.Category`, `ArmorProf`                               | `light`, `medium`, `heavy`, `shield`                                                                                                                                                         |
| Weapon properties         | `Properties.Name`, `Applies.Property`                        | `ammunition`, `finesse`, `heavy`, `light`, `loading`, `reach`, `thrown`, `two-handed`, `versatile`                                                                                           |
| Damage types              | `DmgType`, `Resistances`                                     | `acid`, `bludgeoning`, `cold`, `fire`, `force`, `lightning`, `necrotic`, `piercing`, `poison`, `psychic`, `radiant`, `slashing`, `thunder`; only in `Spells.Damage` and `Items.Effect`: `healing` |
| Area shapes               | `AreaOfEffect.Shape`                                         | `cone`, `cube`, `cylinder`, `emanation`, `line`, `sphere`                                                                                                                                    |
| Casting time              | `CastingTime`                                                | `action`, `bonus-action`, `reaction`, `1-minute`, `10-minutes`, `1-hour`, `8-hours`, `12-hours`, `24-hours`                                                                                  |
| Action kind               | `Action.Kind`, `StandardActions.Kind`                        | `action`, `bonus-action`, `reaction`; only for monsters: `legendary`                                                                                                                         |
| Actions a modifier changes | `Applies.Kind`                                              | `weapon`, `spell`                                                                                                                                                                            |
| Modifier range            | `Applies.Range`                                              | `melee`, `ranged`                                                                                                                                                                            |
| Item types                | `Items.Type`                                                 | `consumable`, `tool`, `ammunition`, `focus`, `pack`, `gear`                                                                                                                                  |
| Hit dice                  | `HitDie`                                                     | `d6`, `d8`, `d10`, `d12`                                                                                                                                                                     |
| Sizes                     | `Species.Size`                                               | `small`, `medium`                                                                                                                                                                            |
| Feat categories           | `Feats.Category`                                             | `origin`, `general`, `fighting-style`, `epic-boon`                                                                                                                                           |
| Feature source            | `Features.Source`                                            | `class`, `subclass`, `species`, `lineage`, `feat`                                                                                                                                            |
| Use recovery              | `Recovery`                                                   | `short-rest` (all, with a short or long rest), `long-rest` (all, only with a long rest), `one-per-short-rest` (one with a short rest, all with a long rest)                                   |

`martial-light` is for the Monk; the Rogue uses `martial-light` and `martial-finesse`. A species' or lineage's `WeaponProf` holds `Weapons.ID` values, not categories; in BaseStats they are added to the categories.
