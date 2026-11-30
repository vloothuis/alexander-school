"use strict";
/* Aardrijkskunde 2V periode 2: exogene processen en het landschap rond Hageveld. */
Toets.start({
  titel: "Oefentoets Aardrijkskunde periode 2",
  ondertitel: "Exogene processen en het landschap van Nederland",
  kleur: "#3d6b35",
  bronnen: {
    kring: "Presentatie exogene processen, dia 24-25 en 42 (kringlopen)",
    verw: "Theorie Exogene processen, B83-84 (verwering)",
    eros: "Theorie Exogene processen, B85-86 (erosie en sedimentatie)",
    glac: "Theorie Exogene processen, B87-88 (gletsjers)",
    riv: "Theorie Exogene processen, B89-90 (rivieren)",
    kust: "Theorie Exogene processen, B91 (kustvormen)",
    wind: "Theorie Exogene processen, B92 (wind)",
    inl: "Boekje Landschap rond Hageveld, blz. 1 (inleiding)",
    pleis: "Boekje Landschap rond Hageveld, blz. 1-5 (Pleistoceen)",
    holo: "Boekje Landschap rond Hageveld, blz. 6-7 (Holoceen)",
    veen: "Boekje Landschap rond Hageveld, blz. 8-10 (cultuurhistorie en laagveen)",
    klei: "Boekje Landschap rond Hageveld, blz. 11-13 (zeeklei)",
    duin: "Boekje Landschap rond Hageveld, blz. 14-18 (duinen)"
  },
  begrippen: [
    { term: "exogene kracht", uitleg: "Kracht die van buitenaf op het aardoppervlak werkt: water, wind, ijs en het weer. De energie komt van de zon.", sectie: "kring", bron: "kring" },
    { term: "endogene kracht", uitleg: "Kracht uit het binnenste van de aarde, zoals vulkanisme, aardbevingen en gebergtevorming.", sectie: "kring", bron: "kring" },
    { term: "landschapskringloop", uitleg: "Verwering, erosie en transport, sedimentatie, gesteentevorming en opheffing door endogene krachten. Dan begint het opnieuw.", sectie: "kring", bron: "kring" },
    { term: "waterkringloop", uitleg: "Water verdampt, condenseert tot wolken, valt als neerslag, infiltreert in de grond of stroomt via rivieren terug naar zee.", sectie: "kring", bron: "kring" },
    { term: "verwering", uitleg: "Het uiteenvallen van gesteente op zijn plek, onder invloed van het weer en de plantengroei.", sectie: "verw", bron: "verw" },
    { term: "fysische (mechanische) verwering", uitleg: "Gesteente valt uit elkaar door temperatuurverschillen of vorst. De samenstelling blijft gelijk.", sectie: "verw", bron: "verw" },
    { term: "biologische verwering", uitleg: "Verwering door levende organismen, bijvoorbeeld wortels die zich in spleten wringen.", sectie: "verw", bron: "verw" },
    { term: "chemische verwering", uitleg: "De samenstelling van het gesteente verandert, bijvoorbeeld door roesten of kalk die oplost in water.", sectie: "verw", bron: "verw" },
    { term: "erosie", uitleg: "Het afschuren en meenemen van gesteente door bewegend water, ijs of wind.", sectie: "verw", bron: "eros" },
    { term: "sedimentatie (afzetting)", uitleg: "Het neerleggen van meegenomen materiaal op een andere plek.", sectie: "verw", bron: "eros" },
    { term: "sediment", uitleg: "Bezinksel: materiaal dat ergens is afgezet. Van groot naar klein: rotsblokken, grind, zand, löss, klei.", sectie: "verw", bron: "eros" },
    { term: "massabeweging", uitleg: "Los materiaal dat door de zwaartekracht naar beneden rolt of glijdt.", sectie: "verw", bron: "eros" },
    { term: "selectief transport", uitleg: "Hoe sneller water of wind beweegt, hoe grotere korrels worden meegenomen. Grote korrels worden het eerst afgezet.", sectie: "verw", bron: "riv" },
    { term: "glaciaal", uitleg: "Door ijs (gletsjers en landijs).", sectie: "vorm", bron: "glac" },
    { term: "fluviatiel", uitleg: "Door rivierwater.", sectie: "vorm", bron: "riv" },
    { term: "eolisch", uitleg: "Door de wind.", sectie: "vorm", bron: "wind" },
    { term: "marien", uitleg: "Door de zee.", sectie: "vorm", bron: "kust" },
    { term: "gletsjer", uitleg: "Firnbekken hoog in de bergen met een ijstong die langzaam naar het dal schuift.", sectie: "vorm", bron: "glac" },
    { term: "landijs", uitleg: "Een dikke ijskap die een groot gebied bedekt, zoals in de ijstijden.", sectie: "vorm", bron: "glac" },
    { term: "morene", uitleg: "Puin dat door een gletsjer of landijs is meegenomen en ongesorteerd is achtergelaten.", sectie: "vorm", bron: "glac" },
    { term: "stuwwal", uitleg: "Heuvel die ontstond doordat landijs sedimenten opzij en omhoog duwde, zoals de Veluwe.", sectie: "vorm", bron: "glac" },
    { term: "U-dal", uitleg: "Dal met steile wanden en een vlakke bodem, uitgeschuurd door een gletsjer die het hele dal vulde.", sectie: "vorm", bron: "glac" },
    { term: "V-dal", uitleg: "Dal dat een snelstromende rivier in de bovenloop uitschuurt. De rivier erodeert alleen de bodem.", sectie: "vorm", bron: "riv" },
    { term: "meander", uitleg: "Ruime rivierbocht in het laagland. Erosie in de buitenbocht, sedimentatie in de binnenbocht.", sectie: "vorm", bron: "riv" },
    { term: "delta", uitleg: "Gebied bij de monding waar de rivier zich door afzetting in veel lopen vertakt.", sectie: "vorm", bron: "riv" },
    { term: "estuarium", uitleg: "Brede trechtervormige riviermonding, uitgeschuurd door eb en vloed.", sectie: "vorm", bron: "riv" },
    { term: "paddenstoelrots", uitleg: "Rots waarvan de onderkant door zand in de wind is afgeschuurd (eolische erosie).", sectie: "vorm", bron: "wind" },
    { term: "aanslibbingskust", uitleg: "Kust waar meer zand wordt aangevoerd dan afgevoerd. De kust groeit aan.", sectie: "vorm", bron: "kust" },
    { term: "strandwal", uitleg: "Zandrug langs de kust die boven water is gekomen. De wind maakt er duinen van.", sectie: "vorm", bron: "kust" },
    { term: "duin", uitleg: "Heuvel van zand die door de wind is opgeworpen. Helm houdt het zand vast.", sectie: "vorm", bron: "kust" },
    { term: "afbraakkust / klifkust", uitleg: "Kust die door de golven wordt afgebroken. Golven ondermijnen de onderkant van het klif.", sectie: "vorm", bron: "kust" },
    { term: "Kwartair", uitleg: "De laatste 2,5 miljoen jaar: het Pleistoceen en het Holoceen.", sectie: "pleis", bron: "pleis" },
    { term: "Pleistoceen", uitleg: "Tijd van de ijstijden, van 2,5 miljoen tot 10.000 jaar geleden.", sectie: "pleis", bron: "pleis" },
    { term: "Holoceen", uitleg: "De warme periode na de laatste ijstijd, van 10.000 jaar geleden tot nu.", sectie: "holo", bron: "holo" },
    { term: "Saale-ijstijd", uitleg: "IJstijd waarin het landijs tot de HUN-lijn (Haarlem-Utrecht-Nijmegen) reikte.", sectie: "pleis", bron: "pleis" },
    { term: "Weichsel-ijstijd", uitleg: "Laatste ijstijd. Het landijs bereikte Nederland niet, maar er was een poolklimaat.", sectie: "pleis", bron: "pleis" },
    { term: "dekzand", uitleg: "Zand dat in de Weichsel-ijstijd door de wind uit de droge Noordzee over Nederland is geblazen.", sectie: "pleis", bron: "pleis" },
    { term: "löss", uitleg: "Heel fijn sediment dat door de wind ver werd meegenomen, vooral naar Zuid-Limburg.", sectie: "pleis", bron: "pleis" },
    { term: "basisveen", uitleg: "Oudste laag uit het Holoceen: veen dat ontstond toen zeespiegel en grondwater stegen.", sectie: "holo", bron: "holo" },
    { term: "oude duinen", uitleg: "Lage duinen op de strandwallen, vanaf ongeveer 5000 jaar geleden. Haarlem is erop gebouwd.", sectie: "holo", bron: "holo" },
    { term: "oude zeeklei", uitleg: "Klei die achter de strandwallen werd afgezet, in een gebied zoals de Waddenzee.", sectie: "holo", bron: "holo" },
    { term: "oppervlakteveen", uitleg: "Laagveenmoeras dat op de oude zeeklei groeide.", sectie: "holo", bron: "holo" },
    { term: "jonge zeeklei", uitleg: "Klei die de zee bij stormvloeden over of in plaats van het oppervlakteveen afzette.", sectie: "holo", bron: "holo" },
    { term: "jonge duinen", uitleg: "Hoge duinen (tot 45 à 50 m) die na de Romeinse tijd ontstonden. Belangrijk voor drinkwater.", sectie: "holo", bron: "duin" },
    { term: "natuurelement", uitleg: "Deel van het landschap dat door de natuur is ontstaan, zoals een duin of veen.", sectie: "land", bron: "inl" },
    { term: "cultuurelement (inrichtingselement)", uitleg: "Deel van het landschap dat door mensen is gemaakt, zoals een dijk, sloot of weg.", sectie: "land", bron: "inl" },
    { term: "laagveen", uitleg: "Veen binnen het bereik van het grondwater. Te nat voor akkerbouw, dus weiland.", sectie: "land", bron: "veen" },
    { term: "inklinking", uitleg: "Het dalen van de bodem als je veen ontwatert, doordat de opwaartse druk van het water wegvalt.", sectie: "land", bron: "veen" },
    { term: "lintbebouwing", uitleg: "Huizen in een lange rij, bijvoorbeeld op een oeverwal langs een rivier.", sectie: "land", bron: "veen" },
    { term: "oeverwal", uitleg: "Hogere strook langs een rivier, ontstaan door zand en klei bij overstromingen.", sectie: "land", bron: "veen" },
    { term: "droogmakerij", uitleg: "Drooggemalen meer met ringdijk, ringvaart, gemalen en rechte verkaveling, zoals de Haarlemmermeer.", sectie: "land", bron: "klei" },
    { term: "zeereep", uitleg: "Duinenrij langs zee die hoog genoeg is om een stormvloed te weerstaan.", sectie: "land", bron: "duin" },
    { term: "geestgrond", uitleg: "Vlak afgegraven oude duinen, gebruikt voor de bollenteelt.", sectie: "land", bron: "duin" }
  ],
  secties: [
    { id: "kring", titel: "Kringlopen en krachten", onderwerpen: [
      { type: "label", fig: "waterkringloop", wat: "deel van de waterkringloop", bron: "kring",
        labels: { 1: "verdamping vanuit zee", 2: "condensatie", 3: "neerslag", 4: "infiltratie", 5: "het grondwater", 6: "gewasverdamping", 7: "rivier", 8: "oceaan" } },
      { varianten: [
        { type: "mc", v: "Welke kracht is een exogene kracht?", juist: "Erosie door een rivier",
          fout: ["Een vulkaanuitbarsting", "Een aardbeving", "Het ontstaan van een plooiingsgebergte"], bron: "eros",
          uitleg: "Exogene krachten werken van buitenaf op het aardoppervlak: water, wind, ijs en het weer. Vulkanen, aardbevingen en gebergtevorming zijn endogeen: ze komen uit de aarde zelf." },
        { type: "mc", v: "Waar komt de energie van exogene krachten vandaan?", juist: "Van de zon (en de zwaartekracht)",
          fout: ["Uit de hete kern van de aarde", "Van de beweging van platen", "Van de maan"], bron: "kring",
          uitleg: "De zon laat water verdampen en zorgt voor wind en weer. Endogene krachten krijgen hun energie uit het binnenste van de aarde." }
      ] },
      { type: "volgorde", v: "Zet de stappen van de landschapskringloop in de goede volgorde, beginnend bij een gebergte.", bron: "kring",
        stappen: ["Gesteente in het gebergte verweert", "Losse stukken worden door water, ijs of wind meegenomen (erosie en transport)", "Het materiaal wordt elders afgezet (sedimentatie)", "Lagen sediment worden samengeperst tot gesteente", "Endogene krachten duwen het gesteente omhoog tot een nieuw gebergte"],
        uitleg: "Verwering, erosie en transport, sedimentatie, gesteentevorming en opheffing. Daarna begint de kringloop opnieuw. Nederland ligt in het deel waar sedimentatie plaatsvindt." },
      { varianten: [
        { type: "mc", v: "Welke twee vormen van erosie kun je rechtstreeks koppelen aan de waterkringloop?", juist: "Glaciale en fluviatiele erosie",
          fout: ["Eolische en mariene erosie", "Eolische en glaciale erosie", "Alleen mariene erosie"], bron: "kring",
          uitleg: "Neerslag wordt ijs (gletsjer) of stromend water (beken en rivieren). Dat ijs en water gaan bewegen en eroderen." },
        { type: "open", v: "Welke twee vormen van erosie kun je rechtstreeks koppelen aan de waterkringloop? Leg uit.", bron: "kring",
          groepen: [{ naam: "glaciaal", woorden: ["glaciaal", "glaciale", "gletsjer", "ijs"] },
                    { naam: "fluviatiel", woorden: ["fluviatiel", "rivier", "beek", "beken"] },
                    { naam: "neerslag", woorden: ["neerslag", "regen", "sneeuw"] }],
          model: "Glaciale en fluviatiele erosie. Neerslag valt als sneeuw en wordt ijs in een gletsjer, of stroomt als water door beken en rivieren. Dat bewegende ijs en water eroderen." }
      ] }
    ] },
    { id: "verw", titel: "Verwering en erosie", onderwerpen: [
      { type: "koppel", v: "Koppel het voorbeeld aan de soort verwering.", bron: "verw", aantal: 3,
        paren: [["Vorst wrikt scheuren in een rots open", "fysische verwering"], ["Boomwortels duwen een rots uit elkaar", "biologische verwering"], ["IJzer in gesteente gaat roesten", "chemische verwering"]],
        uitleg: "Fysisch (mechanisch): het gesteente valt alleen uit elkaar door temperatuurverschillen of vorst. Biologisch: door levende organismen. Chemisch: de samenstelling verandert, bijvoorbeeld door roesten of kalk die oplost in regenwater." },
      { varianten: [
        { type: "mc", v: "In een woestijn vlak bij de evenaar staat een kale rots. Welke verwering verwacht je daar vooral?", juist: "Fysische verwering door grote temperatuurverschillen tussen dag en nacht",
          fout: ["Biologische verwering door boomwortels", "Chemische verwering door veel regen", "Biologische verwering door mos"], bron: "verw",
          uitleg: "Er is geen begroeiing en weinig neerslag. Overdag zet de rots uit, 's nachts krimpt hij. Daardoor ontstaan barsten (fysische verwering)." },
        { type: "mc", v: "Bij welke soort verwering verandert de samenstelling van het gesteente?", juist: "Chemische verwering",
          fout: ["Fysische verwering", "Biologische verwering", "Mechanische verwering"], bron: "verw",
          uitleg: "Bij chemische verwering reageren mineralen met stoffen als zuurstof en water. Bij fysische verwering valt het gesteente alleen uit elkaar." }
      ] },
      { varianten: [
        { type: "open", v: "Leg uit wat het belangrijkste verschil is tussen verwering en erosie.", bron: "eros",
          groepen: [{ naam: "erosie: bewegend medium", woorden: ["beweg", "stromend", "medium", "meegenomen", "afvoer", "transport"] },
                    { naam: "water, wind of ijs", woorden: ["water", "wind", "ijs"] },
                    { naam: "verwering: op de plek uiteenvallen", woorden: ["uiteenvallen", "uit elkaar", "verbrokkel", "op zijn plek", "op de plek", "ter plekke", "blijft liggen"] }],
          model: "Bij verwering valt gesteente op zijn plek uit elkaar. Bij erosie is er een bewegend medium (water, wind of ijs) dat het materiaal afschuurt en meeneemt." },
        { type: "mc", v: "Wat is het belangrijkste verschil tussen verwering en erosie?", juist: "Bij erosie is er een bewegend medium (water, wind of ijs), bij verwering niet",
          fout: ["Verwering gaat sneller dan erosie", "Erosie gebeurt alleen in bergen", "Bij verwering wordt materiaal ver weg vervoerd"], bron: "eros",
          uitleg: "Verwering is het uiteenvallen van gesteente op zijn plek. Erosie is het afschuren en meenemen door bewegend water, ijs of wind." }
      ] },
      { type: "volgorde", v: "Zet deze sedimenten op volgorde van groot naar klein.", bron: "eros",
        stappen: ["rotsblokken", "grind", "zand", "löss", "klei"],
        uitleg: "Van groot naar klein: rotsblokken, grind, zand, löss, klei. Hoe kleiner de korrel, hoe verder hij meegenomen wordt." },
      { varianten: [
        { type: "mc", v: "Een docent nam twee monsters van de oever van de Rijn: A in Zuid-Duitsland bij het Zwarte Woud, B bij Rotterdam. Welk monster heeft de grootste korrels?", juist: "Monster A, want daar stroomt het water het snelst",
          fout: ["Monster B, want daar komt al het sediment samen", "Monster B, want de rivier is daar het breedst", "Ze zijn even groot, want het is dezelfde rivier"], bron: "riv",
          uitleg: "Transport is selectief. In de bovenloop is de stroomsnelheid hoog en worden grote korrels nog meegenomen. Bij de monding stroomt het water langzaam en worden alleen fijne korrels nog vervoerd." },
        { type: "open", v: "Waarom vind je bij de monding van een rivier kleinere korrels dan in de bovenloop?", bron: "riv",
          groepen: [{ naam: "stroomsnelheid", woorden: ["stroomsnelheid", "langzaam", "sneller", "snelheid", "snel"] },
                    { naam: "grote korrels zinken eerder / worden afgezet", woorden: ["afgezet", "bezink", "sedimentatie", "blijven liggen", "zakken", "zinken"] }],
          model: "In de bovenloop is de stroomsnelheid hoog, dus worden ook grote korrels meegenomen. Lager stroomt het water langzamer. De grote korrels worden dan eerder afgezet (sedimentatie). Alleen de kleine korrels komen tot de monding." }
      ] },
      { type: "mc", v: "Wat is massabeweging?", juist: "Los materiaal dat door de zwaartekracht naar beneden rolt of glijdt",
        fout: ["Zand dat door de wind wordt meegenomen", "Een gletsjer die naar het dal schuift", "Water dat in de grond zakt"], bron: "eros",
        uitleg: "Onder invloed van de zwaartekracht zoekt los puin het laagste punt en rolt naar beneden. Dat heet massabeweging." }
    ] },
    { id: "vorm", titel: "IJs, rivieren, zee en wind", onderwerpen: [
      { type: "koppel", v: "Koppel het begrip aan de vorm van erosie.", bron: "eros", aantal: 5,
        paren: [["morene", "glaciaal"], ["U-dal", "glaciaal"], ["stuwwal", "glaciaal"], ["meander", "fluviatiel"], ["V-dal", "fluviatiel"], ["delta", "fluviatiel"], ["paddenstoelrots", "eolisch"], ["klifkust", "marien"], ["strandwal", "marien"]],
        uitleg: "Glaciaal = ijs (morene, U-dal, stuwwal). Fluviatiel = rivier (meander, V-dal, delta, estuarium). Eolisch = wind (paddenstoelrots, duinen). Marien = zee (klifkust, strandwal, aanslibbingskust)." },
      { varianten: [
        { type: "mc", fig: "dalen", v: "Welk dal is door een gletsjer gevormd?", juist: "B, het U-dal", fout: ["A, het V-dal", "Allebei", "Geen van beide"], bron: "glac",
          uitleg: "Een gletsjer vult het hele dal en schuurt ook de wanden hoog uit: een U-dal. Een rivier schuurt alleen de bodem uit: een V-dal (A)." },
        { type: "open", fig: "dalen", v: "Leg uit waarom een gletsjer een U-dal maakt en een rivier een V-dal.", bron: "glac",
          groepen: [{ naam: "gletsjer vult het hele dal", woorden: ["hele dal", "heel dal", "vult", "hoog in het dal", "wanden", "zijkant"] },
                    { naam: "rivier alleen in het laagste deel", woorden: ["laagste", "bodem", "onderkant", "diepste"] }],
          model: "Een gletsjer vult vaak het hele dal. Daardoor vindt erosie tot hoog tegen de wanden plaats en wordt het dal U-vormig. Een rivier erodeert alleen het laagste deel van het dal, waar hij stroomt. Zo ontstaat een V-dal." }
      ] },
      { type: "mc", v: "Hoe herken je sediment dat door een gletsjer is afgezet (een morene)?", juist: "Allerlei korrelgroottes liggen door elkaar (ongesorteerd)",
        fout: ["De korrels zijn netjes op grootte gesorteerd", "Het bestaat alleen uit klei", "Het bestaat alleen uit fijn zand"], bron: "glac",
        uitleg: "IJs neemt alles mee, van grote keien tot klei, en laat het ongesorteerd achter. Een rivier sorteert sediment wel op grootte." },
      { varianten: [
        { type: "mc", fig: "meander", v: "Wat gebeurt er bij nummer 1, de buitenbocht?", juist: "Het water stroomt snel en er is erosie", fout: ["Het water stroomt langzaam en er is sedimentatie", "Er gebeurt niets", "Er is verwering door wortels"], bron: "riv",
          uitleg: "In de buitenbocht (1) stroomt het water het hardst. De oever kalft af (erosie). In de binnenbocht (2) wordt zand afgezet." },
        { type: "mc", fig: "meander", v: "Wat gebeurt er bij nummer 2, de binnenbocht?", juist: "Het water stroomt langzaam en er wordt zand afgezet (sedimentatie)", fout: ["Het water stroomt snel en er is erosie", "De rivier maakt er een V-dal", "Er ontstaat een delta"], bron: "riv",
          uitleg: "In de binnenbocht (2) is de stroomsnelheid laag. Daar wordt materiaal afgezet en groeit de oever aan." },
        { type: "open", fig: "meander", v: "Leg uit waardoor de bochten van een meanderende rivier steeds wijder worden.", bron: "riv",
          groepen: [{ naam: "buitenbocht: snel, erosie", woorden: ["buitenbocht"] }, { naam: "binnenbocht: langzaam, sedimentatie", woorden: ["binnenbocht"] },
                    { naam: "erosie", woorden: ["erosie", "uitslijt", "afkalft", "afkalven", "slijt"] }, { naam: "sedimentatie", woorden: ["sedimentatie", "afgezet", "afzetting", "bezinkt"] }],
          model: "In de buitenbocht stroomt het water het hardst, daar vindt erosie plaats. In de binnenbocht is de stroomsnelheid laag, daar vindt sedimentatie plaats. Zo schuift de hele bocht naar buiten en worden de slingers wijder." }
      ] },
      { varianten: [
        { type: "mc", v: "Wat is het verschil tussen een delta en een estuarium?", juist: "In een delta vertakt de rivier zich door afzetting; een estuarium is een brede trechtermond die door eb en vloed is uitgeschuurd",
          fout: ["Een delta ligt in de bergen, een estuarium bij zee", "In een estuarium wordt veel sediment afgezet, in een delta niet", "Een delta is door ijs gevormd, een estuarium door wind"], bron: "riv",
          uitleg: "Bij een delta bezinkt veel sediment en zoekt de rivier steeds nieuwe uitgangen. Bij een estuarium is de stroming van eb en vloed sterk, dus bezinkt er weinig." },
        { type: "mc", v: "Waar vind je vooral dalvormende rivieren met een V-dal?", juist: "In de bovenloop, waar veel reliëf is en het water snel stroomt",
          fout: ["In de benedenloop bij de monding", "In een delta", "In vlak laagland"], bron: "riv",
          uitleg: "In de bovenloop is de stroomsnelheid hoog. Het water schuurt de bedding uit tot een V-dal. In de benedenloop meandert de rivier." }
      ] },
      { varianten: [
        { type: "mc", v: "Hoe is een paddenstoelrots in de woestijn ontstaan?", juist: "Door eolische erosie: zware zandkorrels waaien laag en schuren de onderkant het hardst af",
          fout: ["Door mariene erosie: golven slaan de onderkant weg", "Door glaciale erosie: een gletsjer schuurde de rots", "Door chemische verwering van de bovenkant"], bron: "wind",
          uitleg: "De wind blaast zand langs de rots. De grootste en zwaarste korrels blijven laag maar schuren het hardst. Daardoor slijt de onderkant het snelst." },
        { type: "open", v: "Leg uit hoe een paddenstoelrots ontstaat.", bron: "wind",
          groepen: [{ naam: "wind (eolisch)", woorden: ["wind", "eolisch", "eolische"] }, { naam: "zand schuurt", woorden: ["zand", "korrel"] },
                    { naam: "onderkant", woorden: ["onderkant", "laag", "onderin", "beneden"] }, { naam: "zware korrels", woorden: ["zwaar", "zwaarste", "groot", "grootste"] }],
          model: "Door eolische erosie. De wind blaast zandkorrels langs de rots. De grootste en zwaarste korrels blijven laag bij de grond, maar schuren het hardst. Daardoor slijt de onderkant het snelst en krijgt de rots een paddenstoelvorm." }
      ] },
      { varianten: [
        { type: "mc", v: "Bij storm en vloed slaan golven de grond onder een kustweg weg, waarna de weg instort. Welk proces is dit?", juist: "Mariene erosie",
          fout: ["Mariene verwering", "Eolische erosie", "Fluviatiele erosie"], bron: "kust",
          uitleg: "Het is erosie, want er is een bewegend medium: het zeewater. Golven ondermijnen de kust, zoals bij een klifkust (afbraakkust)." },
        { type: "mc", v: "Wat gebeurt er bij een aanslibbingskust?", juist: "Er wordt meer zand aangevoerd dan afgevoerd, dus de kust groeit aan",
          fout: ["Golven breken de kust af tot een klif", "De wind blaast het strand weg", "Een rivier zet klei af in een delta"], bron: "kust",
          uitleg: "Bij een aanslibbingskust ontstaan zandbanken en strandwallen. Als die boven water komen, blaast de wind het zand op tot duinen." }
      ] },
      { type: "volgorde", v: "Zet de ontwikkeling van een duin in de goede volgorde.", bron: "kust",
        stappen: ["De zee voert zand aan naar de kust", "Er ontstaan zandbanken en strandwallen", "Bij eb blaast de wind droog zand landinwaarts", "Helm houdt het zand vast en het duin groeit"],
        uitleg: "Duinen ontstaan door zee en wind samen: de zee brengt het zand, de wind blaast het op, en planten als helm houden het vast." }
    ] },
    { id: "pleis", titel: "Pleistoceen", onderwerpen: [
      { type: "volgorde", v: "Zet deze gebeurtenissen op de tijdlijn (oudste eerst).", bron: "pleis",
        stappen: ["Preglaciaal: Oer-Rijn, Oer-Maas, Oer-Elbe en Oer-Weser zetten grind, zand en klei af", "Saale-ijstijd: landijs tot de HUN-lijn, stuwwallen ontstaan", "Weichsel-ijstijd: poolklimaat, de wind zet dekzand en löss af", "Holoceen: het klimaat warmt op en de zeespiegel stijgt"],
        uitleg: "Preglaciaal (voor de Saale), Glaciaal (Saale-ijstijd), Postglaciaal met de Weichsel-ijstijd, en daarna vanaf 10.000 jaar geleden het Holoceen." },
      { type: "koppel", v: "Koppel de periode aan de beschrijving.", bron: "pleis",
        paren: [["Pleistoceen", "tijd van de ijstijden (2,5 miljoen tot 10.000 jaar geleden)"], ["Holoceen", "warme periode na de laatste ijstijd, tot nu"], ["Kwartair", "de laatste 2,5 miljoen jaar"], ["interglaciaal", "warmere periode tussen twee ijstijden"]],
        uitleg: "Het Kwartair bestaat uit het Pleistoceen (ijstijden en tussenijstijden) en het Holoceen (vanaf 10.000 jaar geleden)." },
      { varianten: [
        { type: "mc", v: "Tot waar reikte het landijs in de Saale-ijstijd?", juist: "Tot de lijn Haarlem-Utrecht-Nijmegen", fout: ["Het bereikte Nederland niet", "Tot Limburg", "Alleen tot de Waddeneilanden"], bron: "pleis",
          uitleg: "In de Saale-ijstijd lag de helft van Nederland onder het ijs, tot de HUN-lijn. In de Weichsel-ijstijd bereikte het ijs Nederland niet." },
        { type: "mc", v: "Hoe was het in Nederland tijdens de Weichsel-ijstijd?", juist: "Geen landijs, maar wel een poolklimaat (toendra)",
          fout: ["Het hele land lag onder het ijs", "Het ijs reikte tot de HUN-lijn", "Het was warmer dan nu"], bron: "pleis",
          uitleg: "Het landijs lag net ten noorden van Nederland. Hier was een toendraklimaat met weinig planten en een lage zeespiegel." }
      ] },
      { varianten: [
        { type: "mc", v: "Hoe zijn stuwwallen zoals de Veluwe en de Utrechtse Heuvelrug ontstaan?", juist: "Het landijs duwde de sedimenten aan de rand omhoog",
          fout: ["Rivieren zetten daar veel zand af", "De wind blies daar zand op tot hoge duinen", "Door een vulkaan"], bron: "pleis",
          uitleg: "In de Saale-ijstijd drukte het landijs de aanwezige sedimenten aan zijn randen omhoog, soms tot 100 meter boven zeeniveau." },
        { type: "open", v: "Leg uit hoe een stuwwal ontstaat en noem een voorbeeld in Nederland.", bron: "pleis",
          groepen: [{ naam: "landijs", woorden: ["ijs", "gletsjer"] }, { naam: "omhoog geduwd", woorden: ["omhoog", "opgestuwd", "geduwd", "gedrukt", "druk"] },
                    { naam: "voorbeeld", woorden: ["veluwe", "utrechtse heuvelrug", "holterberg", "nijmegen"] }],
          model: "In de Saale-ijstijd duwde het landijs de sedimenten aan zijn rand omhoog. Zo ontstonden stuwwallen, zoals de Veluwe en de Utrechtse Heuvelrug." }
      ] },
      { type: "mc", v: "Hoe komen de grote zwerfkeien van de hunebedden in Drenthe terecht?", juist: "Het landijs nam ze mee uit Scandinavië", fout: ["De Rijn voerde ze aan uit de Alpen", "Ze zijn door de zee aangespoeld", "Mensen hebben ze uit Duitsland gehaald"], bron: "pleis",
        uitleg: "Gletsjers en landijs zijn de sterkste vervoerders. In de Saale-ijstijd nam het ijs grote keien mee uit Scandinavië." },
      { varianten: [
        { type: "mc", v: "Waardoor ligt er löss in Zuid-Limburg en dekzand in Brabant?", juist: "De wind blies in de ijstijd sediment uit de droge Noordzee; zand viel eerder neer, de fijne löss waaide verder",
          fout: ["Rivieren zetten löss af in Limburg en zand in Brabant", "Het landijs liet ze achter", "De zee zette ze af toen de zeespiegel steeg"], bron: "pleis",
          uitleg: "In de Weichsel-ijstijd lag de Noordzee droog en was er weinig begroeiing. De wind had vrij spel. Grote zandkorrels vielen eerder neer (dekzand), de fijnere löss waaide verder mee tot Limburg." },
        { type: "open", v: "Leg uit waarom dekzand vooral in Brabant en Gelderland ligt en löss in Zuid-Limburg.", bron: "pleis",
          groepen: [{ naam: "wind", woorden: ["wind", "eolisch", "waai", "geblazen"] }, { naam: "Noordzee droog", woorden: ["noordzee"] },
                    { naam: "zand groter, valt eerder", woorden: ["groter", "grote", "zwaar", "eerder"] }, { naam: "löss fijner, verder", woorden: ["fijn", "kleiner", "kleine", "verder"] }],
          model: "In de Weichsel-ijstijd lag de Noordzee droog. De wind blies zand en löss over het land. Zandkorrels zijn groter en vallen eerder neer (dekzand). Löss is fijner en waait verder mee, tot in Zuid-Limburg." }
      ] },
      { type: "mc", v: "Waarom mondden de rivieren in het Preglaciaal veel westelijker uit dan nu?", juist: "De zeespiegel lag veel lager, want veel water was bevroren tot landijs",
        fout: ["Nederland lag toen verder naar het westen", "De rivieren stroomden toen sneller", "De duinen hielden het water tegen"], bron: "pleis",
        uitleg: "In koude perioden zat veel water vast in landijs. De zeespiegel lag lager en de kust lag dus veel westelijker." }
    ] },
    { id: "holo", titel: "Holoceen", onderwerpen: [
      { type: "volgorde", v: "Zet de lagen in West-Nederland op volgorde van ontstaan (oudste eerst).", bron: "holo",
        stappen: ["basisveen", "strandwallen en oude duinen", "oude zeeklei", "oppervlakteveen", "jonge zeeklei", "jonge duinen"],
        uitleg: "Basisveen, strandwallen en oude duinen (rond 5000 jaar geleden), oude zeeklei achter de strandwallen, oppervlakteveen op de oude zeeklei, jonge zeeklei bij stormvloeden, en na de Romeinse tijd de jonge duinen." },
      { varianten: [
        { type: "mc", v: "Hoe ontstond het basisveen?", juist: "De zeespiegel en het grondwater stegen, er ontstonden moerassen waarin dode planten niet vergingen",
          fout: ["De zee zette klei af achter de strandwallen", "De wind blies zand uit de Noordzee", "Het landijs liet plantenresten achter"], bron: "holo",
          uitleg: "Aan het begin van het Holoceen steeg de zeespiegel en dus het grondwater. In de moerassen hoopten plantenresten zich op tot veen. Dit zijn de oudste sedimenten uit het Holoceen." },
        { type: "open", v: "Wat is veen en hoe ontstaat het?", bron: "inl",
          groepen: [{ naam: "planten", woorden: ["plant", "riet", "veenmos"] }, { naam: "nat / moeras / water", woorden: ["moeras", "water", "nat"] },
                    { naam: "vergaan niet", woorden: ["niet vergaan", "vergaan niet", "nauwelijks", "wegrot", "niet helemaal"] }],
          model: "Veen ontstaat op natte, moerassige plekken. Afgestorven planten vallen in het water en vergaan daar nauwelijks. Zo hopen plantenresten zich op tot een laag veen." }
      ] },
      { varianten: [
        { type: "mc", v: "Waarom ontstonden er ongeveer 5000 jaar geleden strandwallen langs de kust?", juist: "De zeespiegel steeg langzamer, waardoor de zee meer zand aanvoerde dan er werd weggeslagen",
          fout: ["De zeespiegel daalde snel", "Rivieren brachten veel zand", "Het landijs schoof zand op"], bron: "holo",
          uitleg: "Toen de zeespiegelstijging afnam, kon de zee zand afzetten. Er vormden zich zandbanken en strandwallen, en de wind maakte er lage (oude) duinen van." },
        { type: "mc", v: "Waar ligt de oude zeeklei?", juist: "Achter de strandwallen, in een gebied zoals de huidige Waddenzee",
          fout: ["Bovenop de jonge duinen", "Onder het basisveen", "In Zuid-Limburg"], bron: "holo",
          uitleg: "Tussen de strandwallen door kwam zeewater in het vlakke gebied erachter. Bij wisseling van eb en vloed bezonk daar klei: de oude zeeklei." }
      ] },
      { type: "mc", v: "Wat wijst erop dat Haarlem op een oude duin is gebouwd?", juist: "De oude naam van de Grote Markt was 't Sand",
        fout: ["Er staan veel molens", "De stad ligt onder zeeniveau", "Er ligt veel klei in de binnenstad"], bron: "holo",
        uitleg: "De oudste delen van Haarlem en Heemstede liggen op de oude duinen. De naam 't Sand verwijst naar die zandgrond." },
      { type: "mc", v: "Hoe hoog kunnen de jonge duinen worden?", juist: "Tot ongeveer 45 à 50 meter", fout: ["Tot ongeveer 10 meter", "Tot ongeveer 2 meter", "Tot ongeveer 200 meter"], bron: "duin",
        uitleg: "De oude duinen (strandwallen) zijn ongeveer 10 meter hoog. De jonge duinen, gevormd na de Romeinse tijd, kunnen tot 45 à 50 meter hoog zijn." }
    ] },
    { id: "land", titel: "Landschappen rond Hageveld", onderwerpen: [
      { type: "label", fig: "kust", wat: "deel", bron: "duin",
        labels: { 1: "het strand", 2: "jonge duinen", 3: "oude duinen (strandwal)", 4: "het veen", 5: "oude zeeklei" } },
      { varianten: [
        { type: "koppel", v: "Koppel het element aan het soort element.", bron: "inl", aantal: 4,
          paren: [["helmgras op een duin", "natuurlijk element"], ["een dijk", "cultuurelement"], ["een veenlaag", "natuurlijk element"], ["een sloot", "cultuurelement"], ["een strandwal", "natuurlijk element"], ["lintbebouwing", "cultuurelement"]],
          uitleg: "Natuurlijke elementen zijn door de natuur ontstaan (duinen, veen, begroeiing). Cultuurelementen (inrichtingselementen) zijn door mensen gemaakt (dijken, wegen, sloten, gebouwen)." },
        { type: "mc", v: "Welk element is een cultuurelement?", juist: "Een ringvaart", fout: ["Een duinpan", "Helmgras", "Een strandwal"], bron: "inl",
          uitleg: "Een ringvaart is door mensen gegraven. Duinpannen, helmgras en strandwallen zijn natuurlijke elementen." }
      ] },
      { type: "koppel", v: "Koppel het landschap aan wat je er ziet.", bron: "veen", aantal: 3,
        paren: [["laagveenlandschap", "weiland met veel sloten en lintbebouwing op een oeverwal"], ["zeekleilandschap (droogmakerij)", "grote rechthoekige akkers, ringdijk en ringvaart"], ["duinlandschap", "helm, duindoorn en bollenvelden op geestgrond"]],
        uitleg: "Laagveen: nat, dus weiland en veel sloten. Droogmakerij (Haarlemmermeer): kleibodem, rechte verkaveling en grote akkers. Duinen: zand met helm en duindoorn; afgegraven oude duinen zijn bollenvelden." },
      { varianten: [
        { type: "mc", v: "Waarom is er in het laagveengebied ten oosten van Hageveld vooral weiland?", juist: "De grond is te nat voor akkerbouw; gras kan wel met de wortels in het water",
          fout: ["De grond is te droog voor gras", "Op veen mag geen akkerbouw", "Er is te veel zand"], bron: "veen",
          uitleg: "Laagveen ligt binnen het bereik van het grondwater. Landbouwgewassen houden van droge voeten; gras doet het ook in natte grond." },
        { type: "open", v: "Wat is inklinking en waarom moesten de sloten in het veen steeds dieper?", bron: "veen",
          groepen: [{ naam: "ontwatering", woorden: ["ontwater", "sloten", "water weg", "droog"] }, { naam: "bodem daalt", woorden: ["daal", "zakt", "lager", "inklink"] },
                    { naam: "opnieuw / steeds", woorden: ["opnieuw", "steeds", "weer", "extra"] }],
          model: "Als je veen ontwatert met sloten, valt de opwaartse druk van het water weg en daalt het grondoppervlak. Dat heet inklinking. Daardoor werd het weer nat en moesten de sloten opnieuw dieper. Zo daalde het veen steeds verder." }
      ] },
      { type: "mc", v: "Waarom staan de huizen langs het Spaarne in een lint?", juist: "Ze staan op de hogere, drogere oeverwal langs de rivier",
        fout: ["Het was verplicht om aan het water te wonen", "Verder van de rivier is de grond te hoog", "Er lag daar een dijk van de Romeinen"], bron: "veen",
        uitleg: "Hoog is droog. Bij overstromingen werd op de oever zand en klei afgezet. Zo ontstond een hogere oeverwal waarop men kon bouwen." },
      { varianten: [
        { type: "volgorde", v: "Zet de ontstaansgeschiedenis van de Haarlemmermeer in de goede volgorde.", bron: "klei",
          stappen: ["Een waddengebied zet oude zeeklei af", "Achter de gesloten oude duinen groeit veen", "Het veen wordt afgegraven voor turf", "Er ontstaat een meer met oude zeeklei op de bodem", "Een ringdijk en ringvaart worden aangelegd en het meer wordt drooggemalen"],
          uitleg: "Waddenzee met klei, zoetwatermoeras met veen, turfwinning, veenplas en meer, en tot slot droogmaking met ringdijk, ringvaart en gemalen zoals de Cruquius." },
        { type: "open", v: "Noem drie kenmerken waaraan je een droogmakerij zoals de Haarlemmermeer herkent.", bron: "klei",
          groepen: [{ naam: "ringdijk / ringvaart", woorden: ["ringdijk", "ringvaart"] }, { naam: "rechte verkaveling", woorden: ["recht", "rechthoek", "regelmatig"] },
                    { naam: "laag / onder NAP", woorden: ["nap", "laag", "onder zeeniveau", "diep"] }, { naam: "gemaal", woorden: ["gemaal", "molen", "drooggemalen", "pomp"] }],
          model: "Een ringdijk met een ringvaart, gemalen die het water wegpompen, een rechthoekige verkaveling met grote akkers, en een bodem van zeeklei op -4 tot -5 meter NAP." }
      ] },
      { varianten: [
        { type: "mc", v: "Waarom zijn de oude duinen vlak afgegraven tot geestgronden?", juist: "Voor de bollenteelt, die een constant grondwater van ongeveer 55 cm onder het maaiveld nodig heeft",
          fout: ["Om er weiland voor koeien te maken", "Om er turf te winnen", "Om er drinkwater te winnen"], bron: "duin",
          uitleg: "Bollen rotten niet in zand, omdat het water er snel in zakt. Door af te graven kwam het grondwater op de juiste diepte." },
        { type: "mc", v: "Waarom liggen veel landgoederen, zoals Leyduin, op de grens van jonge en oude duinen?", juist: "Het zand van de oude duinen stuift niet en is een stevige, droge ondergrond",
          fout: ["Daar is de grond het natst", "Daar ligt vruchtbare zeeklei", "Daar staan de hoogste duinen"], bron: "duin",
          uitleg: "De oude duinen zijn hoger dan het natte veen en klei, en het zand stuift niet meer. Ook staat je huis daar droog bij overstromingen." },
        { type: "mc", v: "Welke belangrijke functie hebben de jonge duinen, bijvoorbeeld de Waterleidingduinen?", juist: "Winning van drinkwater", fout: ["Bollenteelt", "Turfwinning", "Akkerbouw"], bron: "duin",
          uitleg: "De jonge duinen zijn natuurgebied en zorgen voor drinkwater voor grote delen van West-Nederland." }
      ] },
      { type: "koppel", v: "Koppel de bodemsoort aan de eigenschap.", bron: "veen",
        paren: [["zand", "droog, niet vruchtbaar, makkelijk te bewerken"], ["klei", "vruchtbaar, nat, lastig te bewerken"], ["veen", "zeer nat, klinkt in bij ontwatering"]],
        uitleg: "Zand is droog en arm, klei is vruchtbaar maar zwaar, veen is nat en daalt als je het ontwatert." }
    ] }
  ]
});
