package config

import (
	"bytes"
	"strings"

	"github.com/creasty/defaults"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

func LoadConfig[T any](c T) (T, error) {
	err := SetDefault(c)
	if err != nil {
		return c, err
	}

	bs, e := yaml.Marshal(c)
	if e != nil {
		return c, e
	}

	viper.SetConfigType("yaml")
	viper.AutomaticEnv()

	if e = viper.ReadConfig(bytes.NewBuffer(bs)); e != nil {
		return c, e
	}

	bindKeys()

	e = viper.Unmarshal(c)
	if e != nil {
		return c, e
	}

	return c, nil
}

// Issue - https://github.com/spf13/viper/issues/522
func bindKeys() {
	for _, key := range viper.AllKeys() {
		_ = viper.BindEnv(key, strings.ToUpper(strings.ReplaceAll(key, ".", "_")))
	}
}

func SetDefault[T any](c T) error {
	if err := defaults.Set(c); err != nil {
		return err
	}

	return nil
}
