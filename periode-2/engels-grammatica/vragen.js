"use strict";
/*
 * Engels 2V Purple (New Interface 3V) – Unit 3 Relationships en Unit 4 Advertising: grammar.
 * Onderwerpen volgen de Checkbooks 3.11 B en 4.11 B. Zinnen en uitleg zijn zelf geschreven.
 *
 * gat("zin met ___", antwoorden, uitleg): invulvraag. Bij meer gaten is antwoorden een lijst per gat.
 * Elk antwoord is een tekst of een lijst met alle goede vormen (ook samentrekkingen zoals "'s").
 */
function gat(zin, antwoorden, uitleg, v = "Vul de juiste vorm in.") {
  const stukken = zin.split("___");
  const lijst = stukken.length > 2 ? antwoorden : [antwoorden];
  return { type: "vervoeg", v, uitleg,
    vakjes: lijst.map((j, i) => ({ voor: i === 0 ? stukken[0].trim() : "", juist: j, na: stukken[i + 1].trim() })) };
}
const mc = (v, juist, fout, uitleg) => ({ type: "mc", v, juist, fout, uitleg });
const kies = (zin, juist, fout, uitleg) => mc(`Wat past op de puntjes? ${zin}`, juist, fout, uitleg);

Toets.start({
  titel: "Engels – Unit 3 en 4: grammar",
  ondertitel: "Passive · future · relative pronouns · adverbs · both/either/neither · ought to, had better … · past perfect · conjunctions · like/as · present perfect continuous",
  kleur: "#1f5f8b",
  bronnen: {
    u3: "Learnbeat 3.11 Checkbook B: Grammar (Unit 3 Relationships)",
    u4: "Learnbeat 4.11 Checkbook B: Grammar (Unit 4 Advertising)"
  },
  begrippen: [
    { term: "passive", uitleg: "Vorm van to be + past participle. Wat er gebeurt is belangrijker dan wie het doet. The bike was stolen (by a boy).", sectie: "pas", bron: "u3" },
    { term: "future: present simple", uitleg: "Vaste tijden volgens een rooster of dienstregeling. The bus leaves at 7.30.", sectie: "fut", bron: "u3" },
    { term: "future: present continuous", uitleg: "Afspraken en plannen die al geregeld zijn. I'm seeing the dentist on Friday.", sectie: "fut", bron: "u3" },
    { term: "future: be going to", uitleg: "Voornemens, en voorspellingen op basis van wat je nu ziet. Look at that sky! It's going to snow.", sectie: "fut", bron: "u3" },
    { term: "future: will / shall", uitleg: "Spontane besluiten, voorspellingen, beloftes en aanbiedingen. Shall bij een aanbod of voorstel met I of we.", sectie: "fut", bron: "u3" },
    { term: "who / which / that", uitleg: "who = personen, which = dingen, that = allebei (alleen zonder komma ervoor).", sectie: "rel", bron: "u3" },
    { term: "whose / whom", uitleg: "whose = van wie, van wat (bezit). whom = personen, direct na een voorzetsel: to whom.", sectie: "rel", bron: "u3" },
    { term: "where / when", uitleg: "where verwijst naar een plaats, when naar een tijd.", sectie: "rel", bron: "u3" },
    { term: "weglaten (ø)", uitleg: "Je mag who/which/that weglaten als het niet het onderwerp van de bijzin is en er geen komma staat. The film (that) we saw was great.", sectie: "rel", bron: "u3" },
    { term: "adjective", uitleg: "Zegt iets over een zelfstandig naamwoord: wat iets is. A quick answer. Ook na look, feel, smell, sound, taste: You look happy.", sectie: "adv", bron: "u4" },
    { term: "adverb", uitleg: "Zegt hoe iets gebeurt: meestal adjective + -ly. She answered quickly. good → well, fast → fast, hard → hard.", sectie: "adv", bron: "u4" },
    { term: "both / either / neither / none", uitleg: "both = allebei; either = een van beide; neither = geen van beide; none = geen van alle.", sectie: "both", bron: "u4" },
    { term: "ought to / had better / would rather", uitleg: "ought to = zou eigenlijk moeten; had better = kan maar beter; would rather = wil liever. Daarna het hele werkwoord.", sectie: "mod", bron: "u4" },
    { term: "be able to / be allowed to", uitleg: "be able to = kunnen, be allowed to = mogen. Gebruik ze als can of may niet kan, bijvoorbeeld met will of in de present perfect.", sectie: "mod", bron: "u4" },
    { term: "past perfect", uitleg: "had + past participle. Iets gebeurde in het verleden vóór iets anders. When I arrived, the film had started.", sectie: "pp", bron: "u4" },
    { term: "like / as", uitleg: "as + werkwoord, beroep of functie, as ... as. like + naam of zelfstandig naamwoord, en na look/sound/taste/smell/feel.", sectie: "like", bron: "u4" },
    { term: "present perfect continuous", uitleg: "have/has + been + -ing. Iets is in het verleden begonnen en is nog bezig of gebeurt steeds. I've been waiting for an hour.", sectie: "ppc", bron: "u4" }
  ],
  secties: [
    { id: "pas", titel: "Unit 3 · The passive", onderwerpen: [
      { varianten: [
        gat("These phones ___ (make) in Taiwan.", ["are made"], "Present simple passive: am/is/are + past participle.", "Maak de zin passief. Gebruik de present simple."),
        kies("These phones ... in Taiwan.", "are made", ["are make", "made", "are making"], "Present simple passive: are + past participle (made).") ] },
      { varianten: [
        gat("The window ___ (break) during the storm last night.", ["was broken"], "Past simple passive: was/were + past participle. break – broke – broken."),
        kies("The window ... during the storm last night.", "was broken", ["was broke", "is broken", "has broke"], "Past simple passive: was + past participle (broken).") ] },
      { varianten: [
        gat("The car ___ (repair) at the moment.", ["is being repaired"], "Present continuous passive: am/is/are + being + past participle."),
        kies("The car ... at the moment.", "is being repaired", ["is repairing", "is been repaired", "was repaired"], "At the moment = nu bezig: present continuous passive, is being + past participle.") ] },
      { varianten: [
        gat("When we arrived, the hall ___ (decorate) for the party.", ["was being decorated"], "Past continuous passive: was/were + being + past participle."),
        kies("When we arrived, the hall ... for the party.", "was being decorated", ["was decorating", "is being decorated", "were being decorated"], "Past continuous passive met een enkelvoud onderwerp: was being + past participle.") ] },
      { varianten: [
        gat("Harry Potter ___ (write) by J.K. Rowling.", ["was written"], "Wie het deed noem je met by. write – wrote – written."),
        mc("Maak passief: \"Shakespeare wrote Romeo and Juliet.\"", "Romeo and Juliet was written by Shakespeare.",
          ["Romeo and Juliet was wrote by Shakespeare.", "Romeo and Juliet is written by Shakespeare.", "Romeo and Juliet wrote by Shakespeare."],
          "Dezelfde tijd als de actieve zin (past simple): was + past participle (written), en by + wie het deed.") ] },
      { varianten: [
        mc("Maak passief: \"They gave Lisa a prize.\"", "Lisa was given a prize.", ["Lisa was give a prize.", "Lisa gave a prize.", "Lisa is given a prize."],
          "Je kunt de persoon onderwerp maken: Lisa was given a prize. Ook goed: A prize was given to Lisa."),
        gat("Lisa ___ (give) a prize by the jury yesterday.", ["was given"], "Past simple passive: was + given.") ] },
      { varianten: [
        mc("Wanneer gebruik je de passive?", "Als belangrijker is wát er gebeurt dan wie het doet.",
          ["Als iets nog bezig is.", "Als iets in de toekomst gebeurt.", "Als je iets beleefd wilt vragen."],
          "In de passive staat de handeling centraal. Wie het doet, kun je weglaten of noemen met by."),
        gat("English ___ (speak) in many countries.", ["is spoken"], "Present simple passive: is + spoken (speak – spoke – spoken).") ] },
      { varianten: [
        gat("Our tickets ___ (check) when we got on the train.", ["were checked"], "Meervoud in de past simple: were + past participle."),
        kies("The new library ... by the mayor last week.", "was opened", ["opened", "is opened", "was opening"], "Past simple passive: was + past participle.") ] }
    ] },

    { id: "fut", titel: "Unit 3 · The future", onderwerpen: [
      { varianten: [
        kies("The concert ... at 8 pm tonight. It says so on the ticket.", "starts", ["is going to start", "will start", "shall start"], "Een vaste tijd volgens een schema: present simple."),
        gat("Hurry up! The train ___ (leave) at 9.15.", ["leaves"], "Dienstregeling: present simple. Bij he/she/it komt er -s achter.") ] },
      { varianten: [
        kies("I ... my grandparents this Sunday. We've already bought the train tickets.", "am visiting", ["visit", "will visit", "visiting"], "Een plan dat al geregeld is: present continuous."),
        gat("We ___ (have) a barbecue on Saturday. Everybody has been invited.", ["are having", "'re having"], "Al geregeld (iedereen is uitgenodigd): present continuous.") ] },
      { varianten: [
        kies("Look at those black clouds! It ... rain.", "is going to", ["will", "shall", "rains"], "Een voorspelling op basis van wat je nu ziet: be going to."),
        gat("Watch out! You ___ (fall) off that chair!", ["are going to fall", "'re going to fall"], "Je ziet het nu al gebeuren: be going to + hele werkwoord.") ] },
      { varianten: [
        kies("I've decided: next year I ... learn to play the guitar.", "am going to", ["shall", "learn", "am learning to"], "Een voornemen: be going to."),
        gat("My sister ___ (study) medicine after school. She has decided.", ["is going to study", "'s going to study"], "Een voornemen: be going to + hele werkwoord.") ] },
      { varianten: [
        kies("\"The phone is ringing.\" \"I ... get it!\"", "'ll", ["am going to", "am getting", "get"], "Een spontaan besluit, op dit moment genomen: will ('ll)."),
        gat("I'm thirsty. I think I ___ (have) a glass of water.", ["will have", "'ll have"], "Een spontaan besluit: will + hele werkwoord.") ] },
      { varianten: [
        kies("... I open the window for you?", "Shall", ["Will", "Am", "Do"], "Een aanbod met I of we in een vraag: shall."),
        mc("Welke zin is een belofte?", "I promise I'll text you when I get home.", ["The bus leaves at 10.", "It's going to rain.", "We're flying to Rome tomorrow."], "Beloftes, aanbiedingen en voorspellingen doe je met will.") ] },
      { varianten: [
        gat("Don't worry, I ___ (not / be) late.", ["won't be", "will not be"], "Ontkennend met will: won't (will not) + hele werkwoord."),
        kies("I'm sure you ... like the new school.", "will", ["shall", "are", "are liking"], "Een voorspelling (I'm sure, I think): will.") ] }
    ] },

    { id: "rel", titel: "Unit 3 · Relative pronouns", onderwerpen: [
      { varianten: [
        kies("The girl ... sits next to me is from Canada.", "who", ["which", "whose", "where"], "Een persoon: who (of that, want er staat geen komma)."),
        gat("The boy ___ won the race is my cousin.", ["who", "that"], "Een persoon en geen komma: who of that.", "Vul een relative pronoun in.") ] },
      { varianten: [
        kies("I lost the bag ... my aunt gave me.", "which", ["who", "whose", "whom"], "Een ding: which (of that, of weglaten)."),
        gat("This is the phone ___ I bought last week.", ["which", "that"], "Een ding en geen komma: which of that. Weglaten mag hier ook.", "Vul een relative pronoun in.") ] },
      { varianten: [
        kies("That's the man ... dog bit me.", "whose", ["who", "who's", "which"], "Bezit (van wie): whose. Who's betekent who is."),
        gat("I have a friend ___ parents own a restaurant.", ["whose"], "Bezit (van wie): whose.", "Vul een relative pronoun in.") ] },
      { varianten: [
        kies("This is the hotel ... we stayed last summer.", "where", ["which", "when", "who"], "Een plaats: where."),
        gat("Do you remember the day ___ we met?", ["when", "that"], "Een tijd: when. Zonder komma mag ook that of weglaten.", "Vul een relative pronoun in.") ] },
      { varianten: [
        kies("This is the teacher to ... I gave my essay.", "whom", ["who", "which", "that"], "Direct na een voorzetsel (to) gebruik je whom."),
        mc("Welke zin is goed?", "The girl to whom I sent the letter lives in Leeds.", ["The girl to who I sent the letter lives in Leeds.", "The girl to that I sent the letter lives in Leeds.", "The girl to which I sent the letter lives in Leeds."], "Direct na een voorzetsel: whom (personen) of which (dingen).") ] },
      { varianten: [
        mc("In welke zin mag je \"that\" gebruiken?", "The film that we watched was scary.", ["My mum, that works in a hospital, is a nurse.", "Amsterdam, that is the capital, is busy.", "Our dog, that is ten, is very lazy."], "That mag alleen als er geen komma voor de bijzin staat."),
        kies("My brother, ... lives in London, is visiting us.", "who", ["that", "which", "whose"], "Er staat een komma: dan mag that niet. Een persoon: who.") ] },
      { varianten: [
        mc("In welke zin mag je who/which/that weglaten?", "The book (that) I'm reading is great.", ["The man (who) lives next door is nice.", "The bus (which) goes to school is late.", "The girl (who) won the prize is happy."], "Weglaten mag als het woord niet het onderwerp van de bijzin is. In \"I'm reading\" is I het onderwerp."),
        mc("Waarom mag \"who\" NIET weg in: \"The woman who called you is my aunt\"?", "Who is het onderwerp van de bijzin.", ["Er staat een komma.", "Het gaat over een ding.", "Who mag altijd weg."], "Who doet hier zelf iets (who called). Als het onderwerp is, mag het niet weg.") ] }
    ] },

    { id: "adv", titel: "Unit 4 · Adjectives and adverbs", onderwerpen: [
      { varianten: [
        kies("She drives very ...", "carefully", ["careful", "carefuly", "carefull"], "Hoe rijdt ze? Een adverb: careful + -ly."),
        gat("He answered the question ___ (correct).", ["correctly"], "Hoe antwoordde hij? Adverb: correct + -ly.", "Vul het adjective of adverb in.") ] },
      { varianten: [
        kies("This soup smells ...", "good", ["well", "goodly", "nicely"], "Na smell, look, feel, sound en taste gebruik je een adjective."),
        gat("You look ___ (tired). Did you sleep badly?", ["tired"], "Na look gebruik je een adjective.", "Vul het adjective of adverb in.") ] },
      { varianten: [
        kies("Our team played really ... yesterday. We won 5–0!", "well", ["good", "goodly", "nice"], "Het adverb van good is well."),
        gat("She speaks French very ___ (good).", ["well"], "Hoe spreekt ze? Adverb van good: well.", "Vul het adjective of adverb in.") ] },
      { varianten: [
        gat("The children laughed ___ (happy).", ["happily"], "Medeklinker + y wordt -ily.", "Vul het adverb in."),
        gat("The machine works ___ (automatic).", ["automatically"], "-ic wordt -ically.", "Vul het adverb in."),
        gat("Please close the door ___ (gentle).", ["gently"], "-le wordt -ly.", "Vul het adverb in."),
        gat("I'm ___ (true) sorry.", ["truly"], "-ue wordt -uly.", "Vul het adverb in.") ] },
      { varianten: [
        kies("Don't run so ...! I can't keep up.", "fast", ["fastly", "fasted", "fastily"], "Fast is als adverb ook fast."),
        kies("He worked very ... to pass his exam.", "hard", ["hardly", "hardy", "harder"], "Hard (= hard, moeilijk) blijft hard. Hardly betekent nauwelijks.") ] },
      { varianten: [
        mc("Wat betekent: \"I can hardly hear you.\"", "Ik kan je nauwelijks horen.", ["Ik kan je goed horen.", "Ik kan je hard horen.", "Ik kan je niet meer horen."], "Hardly = nauwelijks."),
        mc("Wat betekent \"lately\"?", "de laatste tijd", ["te laat", "later", "langzaam"], "Lately = de laatste tijd. I haven't seen her lately.") ] },
      { varianten: [
        kies("It was an ... difficult test.", "incredibly", ["incredible", "incredibley", "incredibily"], "Een adverb kan ook iets zeggen over een adjective (hoe moeilijk?)."),
        kies("The film was ... boring.", "extremely", ["extreme", "extremly", "extremelly"], "Hoe saai? Een adverb: extreme + -ly.") ] }
    ] },

    { id: "both", titel: "Unit 4 · Both, either, neither, none", onderwerpen: [
      { varianten: [
        kies("... Emma and Noah are coming to the party. (zowel Emma als Noah)", "Both", ["Either", "Neither", "None"], "Both ... and = zowel ... als."),
        gat("I like ___ of them; I can't choose.", ["both"], "Allebei = both.", "Vul both, either, neither of none in.") ] },
      { varianten: [
        kies("You can have ... tea or coffee, but not both.", "either", ["both", "neither", "none"], "Either ... or = óf ... óf."),
        gat("There's a red pen and a blue one. You can use ___.", ["either", "either of them", "either one"], "Een van beide = either.", "Vul both, either, neither of none in.") ] },
      { varianten: [
        kies("... Tom nor Sara knew the answer.", "Neither", ["Either", "Both", "None"], "Neither ... nor = ... niet en ... ook niet."),
        gat("Both answers are wrong. ___ of them is correct.", ["Neither"], "Geen van beide = neither.", "Vul both, either, neither of none in.") ] },
      { varianten: [
        kies("I invited ten friends, but ... of them came.", "none", ["neither", "either", "both"], "Geen van alle (meer dan twee) = none."),
        mc("Welk woord gebruik je voor \"geen van alle\" bij meer dan twee?", "none", ["neither", "either", "both"], "Neither = geen van beide (twee). None = geen van alle (meer dan twee).") ] },
      { varianten: [
        kies("Jake didn't go to school, and Lily didn't ...", "either", ["neither", "too", "both"], "Not ... either = ook niet."),
        kies("Jake didn't go to school, and ... did Lily.", "neither", ["either", "none", "both"], "... and neither did Lily = ... en Lily ook niet.") ] }
    ] },

    { id: "mod", titel: "Unit 4 · Ought to, had better, would rather, be able to, be allowed to", onderwerpen: [
      { varianten: [
        kies("You ... to tell your parents the truth. (zou eigenlijk moeten)", "ought", ["should", "must", "would"], "Ought to + hele werkwoord = zou eigenlijk moeten. Should heeft geen to erachter."),
        mc("Wat betekent: \"You ought to eat more vegetables.\"", "Je zou eigenlijk meer groente moeten eten.", ["Je moet meer groente eten.", "Je wilt liever meer groente eten.", "Je mag meer groente eten."], "Ought to = zou eigenlijk moeten, ongeveer hetzelfde als should.") ] },
      { varianten: [
        kies("It's late. We ... better go home.", "had", ["would", "should", "ought"], "Had better + hele werkwoord = kan maar beter."),
        gat("You'd better ___ (not / be) late again!", ["not be"], "Had better not + hele werkwoord.", "Vul in.") ] },
      { varianten: [
        kies("I would ... stay at home than go to that party.", "rather", ["better", "like", "prefer"], "Would rather = liever willen."),
        mc("Wat betekent: \"She'd rather not talk about it.\"", "Ze wil er liever niet over praten.", ["Ze kan er beter niet over praten.", "Ze mag er niet over praten.", "Ze zou er eigenlijk over moeten praten."], "'d rather = would rather = liever willen.") ] },
      { varianten: [
        kies("I haven't ... to finish my homework yet.", "been able", ["can", "could", "be able"], "Can heeft geen present perfect. Gebruik have been able to."),
        gat("Next year I ___ (kunnen) drive a car. (will)", ["will be able to", "'ll be able to"], "Can kan niet met will. Gebruik will be able to.", "Vul de vorm van be able to in.") ] },
      { varianten: [
        kies("We will ... to use our phones during the trip.", "be allowed", ["can", "may", "allowed"], "Can en may kunnen niet met will. Gebruik will be allowed to."),
        gat("He hasn't ___ (mogen) go out for a week.", ["been allowed to"], "Present perfect van mogen: has been allowed to.", "Vul de vorm van be allowed to in.") ] },
      { varianten: [
        mc("Welke zin is het sterkst?", "You must do it.", ["You ought to do it.", "You should do it.", "You'd rather do it."], "Must is het sterkst. Ought to is iets sterker dan should."),
        mc("Welke zin klinkt het meest als een waarschuwing of dreiging?", "You'd better not do that again.", ["You ought not to do that again.", "You shouldn't do that again.", "You'd rather not do that again."], "Had better klinkt dreigender dan should.") ] }
    ] },

    { id: "pp", titel: "Unit 4 · Past perfect", onderwerpen: [
      { varianten: [
        gat("When we got to the cinema, the film ___ (already / start).", ["had already started", "had started already"], "Het begon vóór we aankwamen: had + past participle."),
        kies("When we got to the cinema, the film had already ...", "started", ["start", "starting", "starts"], "Past perfect: had + past participle.") ] },
      { varianten: [
        gat("After she ___ (finish) her homework, she went out.", ["had finished", "'d finished"], "Eerst huiswerk af (past perfect), daarna ging ze weg (past simple)."),
        mc("Welke handeling gebeurde eerst? \"After he had eaten, he went to bed.\"", "he had eaten", ["he went to bed", "allebei tegelijk", "dat kun je niet weten"], "De past perfect (had eaten) gebeurde vóór de past simple (went).") ] },
      { varianten: [
        gat("I couldn't get in because I ___ (lose) my key.", ["had lost", "'d lost"], "Het verliezen gebeurde eerst: had + lost."),
        kies("She was tired because she ... well.", "hadn't slept", ["didn't slept", "hasn't slept", "hadn't sleep"], "Ontkennend: hadn't + past participle (slept).") ] },
      { varianten: [
        gat("___ you ever ___ (see) snow before you moved to Norway?", [["Had"], ["seen"]], "Vraag: Had + onderwerp + past participle."),
        kies("... they done their work before the teacher came in?", "Had", ["Have", "Did", "Has"], "Vraag in de past perfect: Had + onderwerp + past participle.") ] },
      { varianten: [
        gat("The fence was still wet because they ___ just ___ (paint) it.", [["had"], ["painted"]], "had + past participle."),
        mc("Hoe maak je de past perfect?", "had + past participle", ["have/has + past participle", "was/were + -ing", "had + hele werkwoord"], "Past perfect: had (of 'd) + past participle.") ] }
    ] },

    { id: "conj", titel: "Unit 4 · Conjunctions", onderwerpen: [
      { varianten: [
        kies("I stayed at home ... I was ill.", "because", ["although", "unless", "so"], "Omdat = because."),
        kies("I was ill, ... I stayed at home.", "so", ["because", "although", "until"], "Dus = so.") ] },
      { varianten: [
        kies("She went to school ... she felt ill.", "although", ["because", "so", "unless"], "Hoewel = although / though / even though."),
        kies("He is rich. ..., he never seems to have any money.", "Still", ["So", "Because", "Unless"], "Still = (maar) toch.") ] },
      { varianten: [
        kies("We'll go to the beach tomorrow, ... it rains.", "unless", ["until", "so", "while"], "Tenzij = unless."),
        kies("Wait here ... I come back.", "until", ["unless", "as a result", "however"], "Totdat = until / till.") ] },
      { varianten: [
        kies("Call me ... you get home.", "as soon as", ["unless", "although", "as a result"], "Zodra = as soon as."),
        kies("... I was doing the dishes, my brother was watching TV.", "While", ["Unless", "So", "Although"], "Terwijl (tijd) = while (of as).") ] },
      { varianten: [
        kies("His bike broke. ..., he was late for school.", "As a result", ["Although", "Unless", "While"], "Als gevolg daarvan = as a result."),
        kies("I like big cities. Paris, ..., is amazing.", "for example", ["however", "unless", "finally"], "Bijvoorbeeld = for example / for instance.") ] },
      { varianten: [
        kies("First, mix the eggs and the milk. ..., add the flour. Finally, bake it.", "Next", ["Unless", "Although", "Still"], "Daarna, vervolgens = next (of then)."),
        mc("Wat betekent \"since\" in: \"Since it's raining, we'll stay inside.\"", "aangezien", ["sinds", "zodra", "tenzij"], "Since kan sinds betekenen, maar ook aangezien.") ] },
      { varianten: [
        kies("The test was hard, ... I think I passed.", "yet", ["so", "because", "unless"], "Yet = echter, maar toch."),
        mc("Wat betekent \"however\"?", "maar, echter", ["omdat", "dus", "zodra"], "However = maar, echter. She is clever; however, she is lazy.") ] }
    ] },

    { id: "like", titel: "Unit 4 · Like or as", onderwerpen: [
      { varianten: [
        kies("She works ... a nurse in a hospital.", "as", ["like", "such", "than"], "Een beroep of functie: as."),
        kies("He used his jacket ... a pillow.", "as", ["like", "such", "than"], "De functie van iets: as.") ] },
      { varianten: [
        kies("This sweet tastes ... strawberries.", "like", ["as", "as if", "such"], "Na taste, look, smell, sound, feel + zelfstandig naamwoord: like."),
        kies("They were behaving ... little children.", "like", ["as", "such as", "the way"], "Hoe iemand doet of eruitziet: like.") ] },
      { varianten: [
        kies("My brother is ... tall as my dad.", "as", ["like", "so", "than"], "(Net) zo ... als = as ... as."),
        gat("Is your new school ___ big ___ your old school?", [["as"], ["as"]], "(Net) zo ... als = as ... as.", "Vul like of as in.") ] },
      { varianten: [
        kies("... expected, the weather was terrible.", "As", ["Like", "Such", "Than"], "Er volgt alleen een werkwoord (expected), zonder naam of voornaamwoord: dan moet het as zijn."),
        mc("Welke zin is goed?", "Nobody plays the guitar like Jimi.", ["Nobody plays the guitar as Jimi.", "Nobody plays the guitar as like Jimi.", "Nobody plays the guitar such as Jimi."], "Na like volgt een naam of voornaamwoord, een werkwoord is niet nodig. As Jimi did zou ook goed zijn.") ] },
      { varianten: [
        mc("Welke tip helpt je kiezen tussen like en as?", "Vervang as door \"the way\". Klopt de zin nog, dan is as goed.", ["Gebruik as altijd voor dieren.", "Gebruik like altijd voor een werkwoord.", "Like en as betekenen altijd hetzelfde."], "As kun je vervangen door the way (zoals). Lukt dat niet, gebruik dan like."),
        kies("I love sports with a ball, ... football and tennis.", "such as", ["as", "so", "than"], "Voorbeelden geven: such as (of like).") ] }
    ] },

    { id: "ppc", titel: "Unit 4 · Present perfect continuous", onderwerpen: [
      { varianten: [
        gat("I ___ (wait) for the bus for twenty minutes!", ["have been waiting", "'ve been waiting"], "Begonnen in het verleden en nog bezig: have/has been + -ing."),
        kies("I ... for the bus for twenty minutes!", "have been waiting", ["am waiting", "have waited been", "was waiting"], "Present perfect continuous: have been + -ing.") ] },
      { varianten: [
        gat("It ___ (rain) all day.", ["has been raining", "'s been raining"], "Bij it: has been + -ing."),
        kies("She ... very hard lately.", "has been working", ["have been working", "has been worked", "is working"], "Bij she: has been + -ing.") ] },
      { varianten: [
        gat("They ___ (not / practise) much lately.", ["haven't been practising", "have not been practising", "haven't been practicing", "have not been practicing"], "Ontkennend: haven't been + -ing."),
        kies("He ... much lately. That's why he is so tired.", "hasn't been sleeping", ["hasn't sleeping", "haven't been sleeping", "isn't been sleeping"], "Ontkennend bij he: hasn't been + -ing.") ] },
      { varianten: [
        gat("How long ___ you ___ (learn) English?", [["have"], ["been learning"]], "Vraag: have/has + onderwerp + been + -ing."),
        kies("... she been crying? Her eyes are red.", "Has", ["Have", "Is", "Was"], "Vraag bij she: Has she been + -ing?") ] },
      { varianten: [
        mc("Hoe maak je de present perfect continuous?", "have/has + been + werkwoord + -ing", ["had + past participle", "am/is/are + werkwoord + -ing", "have/has + past participle"], "have/has + been + -ing."),
        mc("Welke zin laat zien dat iemand geïrriteerd is omdat iets steeds gebeurt?", "You've been using my phone again!", ["You used my phone yesterday.", "You will use my phone.", "You had used my phone."], "De present perfect continuous laat zien dat iets al een tijd of steeds weer gebeurt, vaak met een emotie zoals ergernis.") ] }
    ] }
  ]
});
