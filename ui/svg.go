//go:build !wasm

package ui

import (
	cog "webtyp.com/icons/cog/buildassets"
	"webtyp.com/svg"
	"webtyp.com/svg/sprite"
)

// Icons aloja los íconos del menú de «Espacios»; webtyp/ssr los inyecta una vez en la página y el
// menú los usa con <use href="#…">. Geometría de IcoMoon Free (CC BY 4.0), en 16×16.
type Icons struct{}

func (m *Icons) IconID() string { return ID }

func (m *Icons) IconSvg() *sprite.Sprite {
	return sprite.NewSprite(
		// edificio: el grupo «Espacios»
		sprite.Define(svg.Icon(ID), viewBox16,
			sprite.Path("M0 16h8v-16h-8v16zM5 2h2v2h-2v-2zM5 6h2v2h-2v-2zM5 10h2v2h-2v-2zM1 2h2v2h-2v-2zM1 6h2v2h-2v-2zM1 10h2v2h-2v-2zM9 5h7v1h-7zM9 16h2v-4h3v4h2v-9h-7z")),
		// mapa plegado: el mapa del recinto
		sprite.Define(svg.Icon(iconMap), viewBox16,
			sprite.Path("M0 3l5-2v12l-5 2z"), sprite.Path("M6 0.5l5 3v11.5l-5-2.5z"), sprite.Path("M12 3.5l4-3v12l-4 3z")),

		// mover: flechas en cruz
		sprite.Define(svg.Icon(iconMove), viewBox16,
			sprite.Path("M8 0l3 3h-2v4h4v-2l3 3-3 3v-2h-4v4h2l-3 3-3-3h2v-4h-4v2l-3-3 3-3v2h4v-4h-2l3-3z")),
		// editar: lápiz
		sprite.Define(svg.Icon(iconEdit), viewBox16,
			sprite.Path("M13.5 0a2.5 2.5 0 0 1 2.5 2.5c0 .56-.19 1.08-.5 1.5l-1 1-3.5-3.5 1-1c.42-.31.94-.5 1.5-.5zM1 11.5l-1 4.5 4.5-1 9.25-9.25-3.5-3.5-9.25 9.25z")),
		// selección múltiple: marco punteado
		sprite.Define(svg.Icon(iconMulti), viewBox16,
			sprite.Path("M1 1h4v2h-2v2h-2v-4zM11 1h4v4h-2v-2h-2v-2zM1 11h2v2h2v2h-4v-4zM13 11h2v4h-4v-2h2v-2zM6 1h4v2h-4v-2zM6 13h4v2h-4v-2zM1 6h2v4h-2v-4zM13 6h2v4h-2v-4z")),
		// eliminar: basurero
		sprite.Define(svg.Icon(iconTrash), viewBox16,
			sprite.Path("M2 5v10c0 .55.45 1 1 1h9c.55 0 1-.45 1-1v-10h-11zM5 14h-1v-7h1v7zM7 14h-1v-7h1v7zM9 14h-1v-7h1v7zM11 14h-1v-7h1v7zM13.25 2h-3.25v-1.25c0-.41-.34-.75-.75-.75h-3.5c-.41 0-.75.34-.75.75v1.25h-3.25c-.41 0-.75.34-.75.75v1.25h13v-1.25c0-.41-.34-.75-.75-.75zM9 2h-3v-1h3v1z")),
		// configurar: engranaje estándar del ecosistema (webtyp/icons/cog)
		cog.Def(),
	)
}

const viewBox16 = "0 0 16 16"
