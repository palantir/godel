// Copyright 2016 Palantir Technologies, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package defaulttasks

import (
	"sort"
	"strings"

	"github.com/palantir/godel/v2/framework/godel/config"
	"github.com/palantir/godel/v2/framework/internal/pluginsinternal"
	"github.com/pkg/errors"
)

const (
	defaultResolver     = "https://github.com/{{index GroupParts 1}}/{{index GroupParts 2}}/releases/download/v{{Version}}/{{Product}}-{{Version}}-{{OS}}-{{Arch}}.tgz"
	defaultResolverYAML = "https://github.com/{{index GroupParts 1}}/{{index GroupParts 2}}/releases/download/v{{Version}}/{{Product}}-{{Version}}.yml.tgz"
)

var defaultPluginsConfig = config.PluginsConfig{
	DefaultResolvers: []string{
		defaultResolver,
		defaultResolverYAML,
	},
	Plugins: config.ToSinglePluginConfigs([]config.SinglePluginConfig{
		{
			LocatorWithResolverConfig: config.ToLocatorWithResolverConfig(config.LocatorWithResolverConfig{
				Locator: config.ToLocatorConfig(config.LocatorConfig{
					ID: "com.palantir.distgo:dist-plugin:1.121.0",
					Checksums: map[string]string{
						"darwin-amd64": "187179c433589a9d168877eda61486affc7381873ca2e6df7078c46d17e8bdf0",
						"darwin-arm64": "4f27f1b864094444e490bd88a8ea154caefb76d43e1b290352f2bf940871c2af",
						"linux-amd64":  "32240d596b765c857573d2c8d39b8f2a70dafacee7b632a93c759c8c0c782bd4",
						"linux-arm64":  "4f269eb28c25b0a603f9e527738edfec570e86db980f2b9343ec3892d63b2099",
					},
				}),
			}),
		},
		{
			LocatorWithResolverConfig: config.ToLocatorWithResolverConfig(config.LocatorWithResolverConfig{
				Locator: config.ToLocatorConfig(config.LocatorConfig{
					ID: "com.palantir.godel-format-plugin:format-plugin:1.67.0",
					Checksums: map[string]string{
						"darwin-amd64": "a680507f8b6369fd99ad19fa6adf77ab0c6cd3177c66abbe9d3d8f2f872cae90",
						"darwin-arm64": "23d8ce387d0b832d8a7131bd6c48ff301b14c32918433145e807b490e5a24b96",
						"linux-amd64":  "35bde7a4ac9e69b3e6855380174767101d4b99dc63020b5056a33228ba33d671",
						"linux-arm64":  "5363849a1544ff4f5eb87a3b8b207b93fdd24c57caea0521102762e1b80fc2f6",
					},
				}),
			}),
			Assets: config.ToLocatorWithResolverConfigs([]config.LocatorWithResolverConfig{
				{
					Locator: config.ToLocatorConfig(config.LocatorConfig{
						ID: "com.palantir.godel-format-asset-ptimports:ptimports-asset:1.68.0",
						Checksums: map[string]string{
							"darwin-amd64": "c7859674c9639800a807b1a4b2cec87111344839094a7e074358c03b03082c66",
							"darwin-arm64": "37714b5f3224ec6be11df77f11e65a52611df2fc1316a058f83d67f5e6d01110",
							"linux-amd64":  "c1d602af46fff6b537c2eebb12b4a5e8eb2a5812f5eca858cd2080405c803d51",
							"linux-arm64":  "090f2548341444d83134ab68a76e3b20f02f706b9a4d29e9cfd72302b0d1abf5",
						},
					}),
				},
			}),
		},
		{
			LocatorWithResolverConfig: config.ToLocatorWithResolverConfig(config.LocatorWithResolverConfig{
				Locator: config.ToLocatorConfig(config.LocatorConfig{
					ID: "com.palantir.godel-goland-plugin:goland-plugin:1.61.0",
					Checksums: map[string]string{
						"darwin-amd64": "de719952eb3babab395de7cd7d5670d7b7b65d8a9364cd59a65eef53d03617a1",
						"darwin-arm64": "c1c2aa2b3172a66695e4c057270e90323e776e3b107853bcf9f4fcbff05f249b",
						"linux-amd64":  "0eddaf83b819902d9d441f5ed90a250cdf18ad022f615a9bd433220d21d36cf1",
						"linux-arm64":  "6fc4047157c39b1e21aa1f6b001106e01d6568512c186b2c4718709dc09261d0",
					},
				}),
			}),
		},
		{
			LocatorWithResolverConfig: config.ToLocatorWithResolverConfig(config.LocatorWithResolverConfig{
				Locator: config.ToLocatorConfig(config.LocatorConfig{
					ID: "com.palantir.godel-golangci-lint-plugin:golangci-lint-plugin:0.47.0",
					Checksums: map[string]string{
						"darwin-amd64": "8e1991771345b0c2d3975799fbb5a436f922751800b2590be9297f82ab28342e",
						"darwin-arm64": "d002b63ef3cebf93ec3eebe3f17f67df9181041cb7e9b49cb7e60b8458116686",
						"linux-amd64":  "18f4dcb5474e4482391e805e12f6078ccda8ef736e3468ea107495deba4b3d2a",
						"linux-arm64":  "86d72c3c49e434dd517fc3e6ac78646526418eaf2a907d2aa943dee9304146d6",
					},
				}),
			}),
			Assets: config.ToLocatorWithResolverConfigs([]config.LocatorWithResolverConfig{
				{
					Locator: config.ToLocatorConfig(config.LocatorConfig{
						ID: "com.palantir.golangci-lint-palantir:golangci-lint-palantir:0.64.0",
						Checksums: map[string]string{
							"darwin-amd64": "f11dbea9b7db263c9c3e659bca7c5953e20b51382f32713a17584334241457fb",
							"darwin-arm64": "66cc67755a1553acaa82b1f5ccaee147b3145085d143a6a0c33c772168c53119",
							"linux-amd64":  "67b8671b2869dbe6ae4337c62f7f01bd2227862f3c52a2453b11b1c28377e232",
							"linux-arm64":  "ee0b9b54718145ae2b84e038e2574334f5bc7cb5c93d28f58090ca02abde481e",
						},
					}),
				},
				{
					Locator: config.ToLocatorConfig(config.LocatorConfig{
						ID: "com.palantir.golangci-lint-palantir:golangci-lint-palantir-config:0.64.0",
						Checksums: map[string]string{
							"darwin-amd64": "b297a9384c93a7f63bd1cda880e9827bd04e7cf12ef2dac1ba8cb6426e1a175c",
							"darwin-arm64": "b297a9384c93a7f63bd1cda880e9827bd04e7cf12ef2dac1ba8cb6426e1a175c",
							"linux-amd64":  "b297a9384c93a7f63bd1cda880e9827bd04e7cf12ef2dac1ba8cb6426e1a175c",
							"linux-arm64":  "b297a9384c93a7f63bd1cda880e9827bd04e7cf12ef2dac1ba8cb6426e1a175c",
						},
					}),
				},
			}),
		},
		{
			LocatorWithResolverConfig: config.ToLocatorWithResolverConfig(config.LocatorWithResolverConfig{
				Locator: config.ToLocatorConfig(config.LocatorConfig{
					ID: "com.palantir.godel-license-plugin:license-plugin:1.63.0",
					Checksums: map[string]string{
						"darwin-amd64": "5823dc125387e45bce32256f042a7b6f1bca8a48ec44c7ebff6737384910e2ca",
						"darwin-arm64": "24091624cd150290ec58e60252887ec5a3f3b0674d8894af8b7471627c4e005e",
						"linux-amd64":  "150a9076e8947f77e96751819a143aa9490c4c04430f3ec54f79db097eae9498",
						"linux-arm64":  "77ce0ff024d5a7c5a1b574a286ebfe5edc1bc07278872048bb14f4dab6c21407",
					},
				}),
			}),
		},
		{
			LocatorWithResolverConfig: config.ToLocatorWithResolverConfig(config.LocatorWithResolverConfig{
				Locator: config.ToLocatorConfig(config.LocatorConfig{
					ID: "com.palantir.godel-test-plugin:test-plugin:1.63.0",
					Checksums: map[string]string{
						"darwin-amd64": "86289550c3daf74ae2c50fbf147de8631d7f32e4a5e8d6947b4e3f9fc92c8824",
						"darwin-arm64": "6dc141def9174eaae8c0010859fd0b304442e0f39d29923bb5e8d73f4e359659",
						"linux-amd64":  "185270d01527a9e60136235166e03d652be58655c33f44dbdcff78b4e72e2884",
						"linux-arm64":  "51629a4d550fea0e572f4a73ffbeec1b89fb059bb8b09dc197afd7c65cf29057",
					},
				}),
			}),
		},
	}),
}

func BuiltinPluginsConfig() config.PluginsConfig {
	return defaultPluginsConfig
}

func PluginsConfig(cfg config.DefaultTasksConfig) (config.PluginsConfig, error) {
	// start with configuration that uses default resolver
	pluginsCfg := config.PluginsConfig{
		DefaultResolvers: defaultPluginsConfig.DefaultResolvers,
	}
	// append default resolvers provided by the configuration and uniquify
	pluginsCfg.DefaultResolvers = pluginsinternal.Uniquify(append(cfg.DefaultResolvers, pluginsCfg.DefaultResolvers...))

	defaultPluginKeys := make(map[string]struct{})
	for _, currPlugin := range defaultPluginsConfig.Plugins {
		currKey := locatorIDWithoutVersion(currPlugin.Locator.ID)
		defaultPluginKeys[currKey] = struct{}{}

		var assets []config.LocatorWithResolverConfig
		for _, asset := range currPlugin.Assets {
			assets = append(assets, config.LocatorWithResolverConfig(asset))
		}
		taskCfgV0, ok := cfg.Tasks[currKey]
		if !ok {
			// if custom configuration is not specified, use default and continue
			pluginsCfg.Plugins = append(pluginsCfg.Plugins, currPlugin)
			continue
		}
		taskCfg := config.SingleDefaultTaskConfig(taskCfgV0)

		// custom configuration was non-empty: start it with default LocatorWithResolver configuration
		currCfg := config.SinglePluginConfig{
			LocatorWithResolverConfig: currPlugin.LocatorWithResolverConfig,
		}
		if taskCfg.Locator.ID != "" {
			currCfg.Locator = taskCfg.Locator
		}
		if taskCfg.Resolver != "" {
			currCfg.Resolver = taskCfg.Resolver
		}

		currCfg.Assets = append(currCfg.Assets, config.ToLocatorWithResolverConfigs(assetConfigFromDefault(assets, taskCfg))...)
		currCfg.Assets = append(currCfg.Assets, taskCfg.Assets...)
		pluginsCfg.Plugins = append(pluginsCfg.Plugins, config.ToSinglePluginConfig(currCfg))
	}

	var invalidKeys []string
	for providedDefaultCfgKey := range cfg.Tasks {
		if _, ok := defaultPluginKeys[providedDefaultCfgKey]; ok {
			continue
		}
		invalidKeys = append(invalidKeys, providedDefaultCfgKey)
	}
	sort.Strings(invalidKeys)

	if len(invalidKeys) > 0 {
		var validKeys []string
		for k := range defaultPluginKeys {
			validKeys = append(validKeys, k)
		}
		sort.Strings(validKeys)
		return config.PluginsConfig{}, errors.Errorf("default-task key(s) specified but are not valid: %v. Valid values: %v", invalidKeys, validKeys)
	}

	return pluginsCfg, nil
}

func assetConfigFromDefault(baseCfg []config.LocatorWithResolverConfig, cfg config.SingleDefaultTaskConfig) []config.LocatorWithResolverConfig {
	if cfg.ExcludeAllDefaultAssets {
		return nil
	}
	exclude := make(map[string]struct{})
	for _, currExclude := range cfg.DefaultAssetsToExclude {
		exclude[currExclude] = struct{}{}
	}
	var out []config.LocatorWithResolverConfig
	for _, asset := range baseCfg {
		if _, ok := exclude[locatorIDWithoutVersion(asset.Locator.ID)]; ok {
			continue
		}
		out = append(out, asset)
	}
	return out
}

func locatorIDWithoutVersion(locatorID string) string {
	parts := strings.Split(locatorID, ":")
	return strings.Join(parts[:2], ":")
}
