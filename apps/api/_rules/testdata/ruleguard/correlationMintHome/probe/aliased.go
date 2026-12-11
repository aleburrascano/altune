package probe

import corr "altune/api/shared/correlation"

func FreshFromAliasedImport() corr.ID {
	return corr.New()
}
