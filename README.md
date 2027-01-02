# Tidal for cliamp

Install this standalone WebAssembly provider with a cliamp build that supports external Wasm providers. The repository includes `tidal.wasm`.

You install plugins at your own risk. Review the source and permissions before you approve a plugin.

```sh
cliamp plugins install cliamp/provider-tidal
cliamp setup tidal
cliamp --provider tidal
```

Select the provider and press Enter to sign in. Approve the device code in your browser. Choose `low`, `high`, `lossless` or `hires` for `quality`. The account and track determine the available stream. Your personalized Tidal Mixes appear under the **Mixes** section, and Track Radio is exposed through the `related` provider capability (`provider.related`).

The sign-in uses a built-in device client, so you need no Tidal developer account. An app from the TIDAL Developer Portal cannot sign in, because TIDAL allows the device flow only for its own clients. If TIDAL revokes the built-in client, set `client_id` and `client_secret` of another device client in `cliamp setup tidal`.

## Configuration

Open `cliamp setup` and select **Tidal** under **Provider Plugins**. Press `Ctrl+S` to save. Press `p` to open the provider or `d` to make it your startup source.

Use `[plugins.tidal]` in `config.toml` for ordinary settings. `cliamp setup tidal` puts secret values in the plugin credential store. Restart cliamp after setup.

| Key | Storage |
|---|---|
| `client_id` | Plugin config |
| `client_secret` | Credential store |
| `quality` | Plugin config |
| `favorites_sort` | Plugin config |

`favorites_sort` orders Favorite Tracks: `newest` (default), `oldest`, `title`, `artist` or `album`.

The module requests these permissions: `provider`, `http`, `credentials`, `browser`. Inspect `plugin.json` for all features.

## Build and test

Use Go 1.26.11 and the cliamp CLI. `plugin.json` declares settings and permissions. The build embeds `setup.json` with the form hints and rules. The SDK and service code are in this repository. The build does not need a cliamp checkout.

```sh
make check
cliamp plugins install ./tidal.wasm
```

The unit tests use local fixtures and no personal account. To update an installation from GitHub, run `cliamp plugins update tidal`.

## Credits

Maarten Jacobs, [@tarzan](https://github.com/tarzan), built the original Tidal provider in cliamp before the move to WebAssembly. See [bjarneo/cliamp#313](https://github.com/bjarneo/cliamp/pull/313), [bjarneo/cliamp#356](https://github.com/bjarneo/cliamp/pull/356), [bjarneo/cliamp#357](https://github.com/bjarneo/cliamp/pull/357) and [bjarneo/cliamp#370](https://github.com/bjarneo/cliamp/pull/370).

## License

The source derives from the cliamp provider. See [LICENSE](LICENSE).
