package app

import "github.com/dannyben/commando/internal/settings"

func (v *view) announceBoolean(enabled bool) {
	if enabled {
		v.playSound(interactionSounds[eventEnabled])
	} else {
		v.playSound(interactionSounds[eventDisabled])
	}
}

// Both widgets and direct commands use the field's declared type. New boolean
// fields automatically join the on/off policy without adding feature sounds.
func (v *view) announceSettingChange(key string, value settings.Value) {
	definition, ok := settings.CatalogueDefault.Definition(key)
	if ok && definition.Kind == settings.Boolean {
		v.announceBoolean(value.Bool)
	} else {
		v.announceInteraction(eventValueChanged)
	}
}
