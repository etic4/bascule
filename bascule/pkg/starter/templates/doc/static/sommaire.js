// Remplit le sommaire avec les titres de la page. Bascule leur donne un identifiant.
const sommaire = document.querySelector('.sommaire');
const titres = document.querySelectorAll('article :is(h2, h3)[id]');

if (titres.length > 1) {
    const intitule = document.createElement('p');
    intitule.textContent = 'Sur cette page';
    sommaire.append(intitule);
    for (const titre of titres) {
        const lien = document.createElement('a');
        lien.href = '#' + titre.id;
        lien.textContent = titre.textContent;
        lien.className = titre.localName;
        sommaire.append(lien);
    }
    sommaire.hidden = false;
}
