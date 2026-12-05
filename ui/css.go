//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widgetstyle"
)

// RenderCSS es la hoja de estilos de las cuatro etapas del mapa (ver docs/ui-reference).
func (r *RootView) RenderCSS() *css.Stylesheet {
	return widgetstyle.For(r).
		Root(widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Pad(widgetstyle.Space2)).
		Part(PartStage, widgetstyle.Stack(widgetstyle.Space2)).
		Part(PartHeader, widgetstyle.Row(widgetstyle.Space4), widgetstyle.DividerBelow(), widgetstyle.Pad(widgetstyle.Space2)).
		On(css.Mobile, PartHeader, widgetstyle.Row(widgetstyle.Space1), widgetstyle.Pad(widgetstyle.Space1)).
		Part(PartActions, widgetstyle.Row(widgetstyle.Space2), widgetstyle.PushEnd()).
		Part(PartFooter, widgetstyle.Row(widgetstyle.Space3), widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space2)).
		Part(PartButton, widgetstyle.Button(widgetstyle.Panel)).
		Part(PartPrimary, widgetstyle.Button(widgetstyle.Primary)).
		Part(PartDanger, widgetstyle.Button(widgetstyle.Subtle)).
		Part(PartDelete, widgetstyle.Button(widgetstyle.Danger)).
		Part(PartFloor, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusLg)).
		Part(PartFloorHeader, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartFloorBadge, widgetstyle.IconBox(widgetstyle.IconMd), widgetstyle.CenterContent(), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.As(widgetstyle.Primary)).
		Part(PartFloorName, widgetstyle.Grow(), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartFloorCount, widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartPanel, widgetstyle.Stack(widgetstyle.Space3), widgetstyle.As(widgetstyle.Panel), widgetstyle.Pad(widgetstyle.Space3), widgetstyle.Round(widgetstyle.RadiusLg)).
		Part(PartPanelTitle, widgetstyle.Heading()).
		Part(PartField, widgetstyle.Stack(widgetstyle.Space1), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartInput, widgetstyle.As(widgetstyle.Field), widgetstyle.ControlBox(), widgetstyle.PadInline(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd)).
		Part(PartSeg, widgetstyle.Row(widgetstyle.Space1)).
		Part(PartSegItem, widgetstyle.Button(widgetstyle.Subtle)).
		When(widget.Selected, PartSegItem, widgetstyle.As(widgetstyle.AccentInverse)).
		Part(PartContent, widgetstyle.Stack(widgetstyle.Space2)).
		Part(PartAside, widgetstyle.Stack(widgetstyle.Space2)).
		// «Operación»: todos los pisos lado a lado, dos a la vista si la pantalla lo permite y uno en el teléfono; el
		// tercero queda a un desliz (D2 de ROOM_MAP_MASTER_PLAN, como la referencia de diseño).
		Part(PartHelpLine, widgetstyle.Row(widgetstyle.Space3), widgetstyle.FontSize(widgetstyle.TextSm), widgetstyle.Glyph(widgetstyle.Subtle)).
		Part(PartSmallButton, widgetstyle.Button(widgetstyle.Panel), widgetstyle.ControlBoxCompact()).
		Part(PartToolbar, widgetstyle.Row(widgetstyle.Space2), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartFloorStrip, widgetstyle.ScrollRow(widgetstyle.Space2), widgetstyle.PagesInView(2), widgetstyle.KeepSize()). // entera: nunca se encoge a la altura de la pantalla
		On(css.Mobile, PartFloorStrip, widgetstyle.ScrollRow(widgetstyle.Space2), widgetstyle.PagesInView(1)).
		Part(PartLegend, widgetstyle.Row(widgetstyle.Space3), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartLegendItem, widgetstyle.Row(widgetstyle.Space1)).
		Part(PartSwatchBox, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.Highlight)).
		Part(PartSwatchShared, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.Inset)).
		Part(PartSwatchStore, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.AccentWash)).
		Part(PartSwatchLeased, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.AccentOutline)).
		Part(PartSwatchFree, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.As(widgetstyle.Field)).
		Part(PartItem, widgetstyle.Row(widgetstyle.Space2), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.As(widgetstyle.Panel), widgetstyle.Interactive(widgetstyle.Panel), widgetstyle.SkipOffscreen()).
		When(widget.Selected, PartItem, widgetstyle.As(widgetstyle.AccentWash)).
		Part(PartItemInfo, widgetstyle.Stack(widgetstyle.SpaceNone), widgetstyle.Grow()).
		Part(PartItemName, widgetstyle.Grow(), widgetstyle.FontWeight(widgetstyle.WeightMedium)).
		Part(PartRoomName, widgetstyle.FontSize(widgetstyle.TextXs), widgetstyle.FontWeight(widgetstyle.WeightBold)).
		Part(PartMiniWeek, widgetstyle.FixedGrid(6, widgetstyle.SpaceNone)).
		Part(PartMiniCell, widgetstyle.As(widgetstyle.Inset), widgetstyle.Round(widgetstyle.RadiusSm), widgetstyle.PadEdge(widgetstyle.EdgeTop, widgetstyle.Space1)).
		When(widget.Selected, PartMiniCell, widgetstyle.As(widgetstyle.Primary)).
		Part(PartAssignRow, widgetstyle.Row(widgetstyle.Space2)).
		Part(PartAlertsList, widgetstyle.Stack(widgetstyle.Space2), widgetstyle.Capped(widgetstyle.ExtentMost), widgetstyle.Scroll()).
		Part(PartAlertDot, widgetstyle.IconBox(widgetstyle.IconSm), widgetstyle.Round(widgetstyle.RadiusFull), widgetstyle.As(widgetstyle.Danger)).
		Part(PartGuide, widgetstyle.Row(widgetstyle.Space2), widgetstyle.Pad(widgetstyle.Space2), widgetstyle.Round(widgetstyle.RadiusMd), widgetstyle.As(widgetstyle.Highlight), widgetstyle.FontSize(widgetstyle.TextSm)).
		Part(PartBoxIcon, widgetstyle.IconBox(widgetstyle.IconSm)).
		Part(PartRoomLayer, widgetstyle.Animate(widgetstyle.MotionFast)).
		When(widget.Receded, PartRoomLayer, widgetstyle.Recede(widgetstyle.Dim), widgetstyle.PassThrough()).
		Part(PartRoomBtn, widgetstyle.Animate(widgetstyle.MotionFast)).
		When(widget.Receded, PartRoomBtn, widgetstyle.Recede(widgetstyle.DimBlur)).
		Part(PartRoomDim, widgetstyle.Animate(widgetstyle.MotionFast)).
		When(widget.Receded, PartRoomDim, widgetstyle.Recede(widgetstyle.Dim)).
		Part(PartInfoBtn, widgetstyle.As(widgetstyle.Bare), widgetstyle.KeepSize(), widgetstyle.CenterContent(), widgetstyle.Pad(widgetstyle.Space1), widgetstyle.Glyph(widgetstyle.Subtle)).
		Cue(widget.Hover, PartInfoBtn, widgetstyle.Glyph(widgetstyle.Accent)).
		When(widget.Selected, PartInfoBtn, widgetstyle.Glyph(widgetstyle.Accent)).
		Stylesheet()
}
