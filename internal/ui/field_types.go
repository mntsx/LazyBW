package ui

import "github.com/miguelmnts/lazybw-go/internal/vault"

// customFieldOption describes a field-picker option. Website is a special
// login-only operation that appends a URI to login.uris, not a custom field.
type customFieldOption struct {
	Name          string
	Icon          string
	BitwardenType int
	InitialValue  string
}

var CustomFieldOptions = schemaCustomFieldOptions()

// schemaCustomFieldOptions builds the field picker from the Bitwarden dictionary.
func schemaCustomFieldOptions() []customFieldOption {
	result := make([]customFieldOption, 0)
	for _, entry := range vault.Schema().CustomFieldTypes {
		result = append(result, customFieldOption{
			Name: entry.Name, Icon: entry.Icon,
			BitwardenType: entry.ID, InitialValue: entry.InitialValue,
		})
	}
	return result
}

var WebsiteFieldOption = customFieldOption{
	Name:          vault.Schema().WebsiteField.Name,
	Icon:          vault.Schema().WebsiteField.Icon,
	BitwardenType: vault.Schema().WebsiteField.ID,
}

// FieldOptions returns the options actually supported by the selected item.
func FieldOptions(item *vault.Item) []customFieldOption {
	options := make([]customFieldOption, 0, len(CustomFieldOptions)+1)
	for _, option := range CustomFieldOptions {
		if option.BitwardenType == 3 && (item == nil || item.Type() != vault.Login) {
			continue
		}
		options = append(options, option)
	}
	if item != nil && item.Type() == vault.Login {
		options = append(options, WebsiteFieldOption)
	}
	return options
}
