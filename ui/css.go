//go:build !wasm

package ui

import (
	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

// RenderCSS es la hoja de estilos de las cuatro etapas del mapa (ver docs/ui-reference).
func (r *RootView) RenderCSS() *css.Stylesheet {
	return style.For(r).
		Root(style.Stack(style.Space2), style.Pad(style.Space2)).
		Part(PartStage, style.Stack(style.Space2)).
		Part(PartHeader, style.Row(style.Space4), style.DividerBelow(), style.Pad(style.Space2)).
		On(css.Mobile, PartHeader, style.Row(style.Space1), style.Pad(style.Space1)).
		Part(PartActions, style.Row(style.Space2), style.PushEnd()).
		Part(PartFooter, style.Row(style.Space3), style.PadEdge(style.EdgeTop, style.Space2)).
		Part(PartButton, style.Button(style.Panel)).
		Part(PartPrimary, style.Button(style.Primary)).
		Part(PartDanger, style.Button(style.Subtle)).
		Part(PartDelete, style.Button(style.Danger)).
		Part(PartFloor, style.Stack(style.Space2), style.As(style.Panel), style.Pad(style.Space2), style.Round(style.RadiusLg)).
		Part(PartFloorHeader, style.Row(style.Space2)).
		Part(PartFloorBadge, style.IconBox(style.IconMd), style.CenterContent(), style.Round(style.RadiusMd), style.As(style.Primary)).
		Part(PartFloorName, style.Grow(), style.FontWeight(style.WeightBold)).
		Part(PartFloorCount, style.FontSize(style.TextSm)).
		Part(PartPanel, style.Stack(style.Space3), style.As(style.Panel), style.Pad(style.Space3), style.Round(style.RadiusLg)).
		Part(PartPanelTitle, style.Heading()).
		Part(PartField, style.Stack(style.Space1), style.FontSize(style.TextSm)).
		Part(PartInput, style.As(style.Field), style.ControlBox(), style.PadInline(style.Space2), style.Round(style.RadiusMd)).
		Part(PartSeg, style.Row(style.Space1)).
		Part(PartSegItem, style.Button(style.Subtle)).
		When(widget.Selected, PartSegItem, style.As(style.AccentInverse)).
		Part(PartContent, style.Stack(style.Space2)).
		Part(PartAside, style.Stack(style.Space2)).
		// «Operación»: todos los pisos lado a lado, dos a la vista si la pantalla lo permite y uno en el teléfono; el
		// tercero queda a un desliz (D2 de ROOM_MAP_MASTER_PLAN, como la referencia de diseño).
		Part(PartHelpLine, style.Row(style.Space3), style.FontSize(style.TextSm), style.Glyph(style.Subtle)).
		Part(PartSmallButton, style.Button(style.Panel), style.ControlBoxCompact()).
		Part(PartToolbar, style.Row(style.Space2), style.FontSize(style.TextSm)).
		Part(PartFloorStrip, style.ScrollRow(style.Space2), style.PagesInView(2), style.KeepSize()). // entera: nunca se encoge a la altura de la pantalla
		On(css.Mobile, PartFloorStrip, style.ScrollRow(style.Space2), style.PagesInView(1)).
		Part(PartLegend, style.Row(style.Space3), style.FontSize(style.TextSm)).
		Part(PartLegendItem, style.Row(style.Space1)).
		Part(PartSwatchBox, style.IconBox(style.IconSm), style.Round(style.RadiusSm), style.As(style.Highlight)).
		Part(PartSwatchShared, style.IconBox(style.IconSm), style.Round(style.RadiusSm), style.As(style.Inset)).
		Part(PartSwatchStore, style.IconBox(style.IconSm), style.Round(style.RadiusSm), style.As(style.AccentWash)).
		Part(PartSwatchLeased, style.IconBox(style.IconSm), style.Round(style.RadiusSm), style.As(style.AccentOutline)).
		Part(PartSwatchFree, style.IconBox(style.IconSm), style.Round(style.RadiusSm), style.As(style.Field)).
		Part(PartItem, style.Row(style.Space2), style.Pad(style.Space2), style.Round(style.RadiusMd), style.As(style.Panel), style.Interactive(style.Panel), style.SkipOffscreen()).
		When(widget.Selected, PartItem, style.As(style.AccentWash)).
		Part(PartItemInfo, style.Stack(style.SpaceNone), style.Grow()).
		Part(PartItemName, style.Grow(), style.FontWeight(style.WeightMedium)).
		Part(PartRoomName, style.FontSize(style.TextXs), style.FontWeight(style.WeightBold)).
		Part(PartMiniWeek, style.FixedGrid(6, style.SpaceNone)).
		Part(PartMiniCell, style.As(style.Inset), style.Round(style.RadiusSm), style.PadEdge(style.EdgeTop, style.Space1)).
		When(widget.Selected, PartMiniCell, style.As(style.Primary)).
		Part(PartAssignRow, style.Row(style.Space2)).
		Part(PartAlertsList, style.Stack(style.Space2), style.Capped(style.ExtentMost), style.Scroll()).
		Part(PartAlertDot, style.IconBox(style.IconSm), style.Round(style.RadiusFull), style.As(style.Danger)).
		Part(PartGuide, style.Row(style.Space2), style.Pad(style.Space2), style.Round(style.RadiusMd), style.As(style.Highlight), style.FontSize(style.TextSm)).
		Part(PartBoxBar, style.Row(style.Space1), style.OneLine(), style.Width(style.Content), style.As(style.Panel), style.Round(style.RadiusMd), style.Pad(style.Space1), style.Raise(style.Floating)).
		Part(PartBoxBtn, style.Row(style.SpaceNone), style.CenterContent(), style.KeepSize(), style.Pad(style.Space1), style.Round(style.RadiusSm), style.As(style.Subtle), style.Interactive(style.Subtle)).
		When(widget.Selected, PartBoxBtn, style.As(style.AccentInverse)).
		Part(PartBoxIcon, style.IconBox(style.IconSm)).
		Part(PartRoomLayer, style.Animate(style.MotionFast)).
		When(widget.Receded, PartRoomLayer, style.Recede(style.Dim), style.PassThrough()).
		Part(PartRoomBtn, style.Animate(style.MotionFast)).
		When(widget.Receded, PartRoomBtn, style.Recede(style.DimBlur)).
		Part(PartRoomDim, style.Animate(style.MotionFast)).
		When(widget.Receded, PartRoomDim, style.Recede(style.Dim)).
		Part(PartInfoBtn, style.As(style.Bare), style.KeepSize(), style.CenterContent(), style.Pad(style.Space1), style.Glyph(style.Subtle)).
		Cue(widget.Hover, PartInfoBtn, style.Glyph(style.Accent)).
		When(widget.Selected, PartInfoBtn, style.Glyph(style.Accent)).
		Stylesheet()
}
