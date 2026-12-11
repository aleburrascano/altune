package probe

import corr "altune/api/shared/correlation"

func FromAliasedImport(raw string) corr.ID {
	return corr.ID(raw)
}
