// Project: Tribunal contributors
// Author: Indrit Zeqiri

package azureconfig

import (
	"net/url"
	"regexp"
	"strings"

	"uuid"
)

const (
	armHost             = "management.azure.com"
	armEndpoint         = "https://" + armHost
	armAudience         = "https://management.core.windows.net"
	armScope            = armAudience + "/.default"
	storageVersionQuery = "api-version=2026-04-01"
	subPath             = "/subscriptions/"
	groupPath           = "/resourceGroups/"
	accountPath         = "/providers/Microsoft.Storage/storageAccounts/"
	groupGrammar        = `^[a-zA-Z0-9_.()-]{1,90}$`
	accountGrammar      = `^[a-z0-9]{3,24}$`
)

var (
	groupName   = regexp.MustCompile(groupGrammar)
	accountName = regexp.MustCompile(accountGrammar)
)

type storageTarget struct{ sub, group, account string }

func parseStorageTarget(sub, group, account string) (storageTarget, bool) {
	id, err := uuid.Parse(sub)
	if err != nil || id == (uuid.UUID{}) || !strings.EqualFold(id.String(), sub) ||
		!groupName.MatchString(group) || strings.HasSuffix(group, ".") || !accountName.MatchString(account) {
		return storageTarget{}, false
	}
	return storageTarget{sub: id.String(), group: group, account: account}, true
}

func (t storageTarget) path() string {
	return subPath + t.sub + groupPath + t.group + accountPath + t.account
}

func (t storageTarget) escapedPath() string {
	return subPath + t.sub + groupPath + url.PathEscape(t.group) + accountPath + t.account
}
