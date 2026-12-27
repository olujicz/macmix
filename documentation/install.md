# Install from source and tab completion

Most people should [install with Homebrew](../README.md#install), which also
sets up tab completion.

## Build from source

You need a Mac with Apple silicon and macOS 15 or later, the Xcode Command Line
Tools (`xcode-select --install`), and the
[Blood](https://github.com/anomalyco/blood) compiler. Install the Blood version
that MacMix uses:

```sh
curl -fsSLO https://raw.githubusercontent.com/anomalyco/blood/v0.0.25/tools/install/install.sh
sh install.sh --version 0.0.25
export PATH="$HOME/.blood/bin:$PATH"
```

Then build MacMix into `~/.local/bin`:

```sh
git clone https://github.com/olujicz/macmix.git
cd macmix
mkdir -p ~/.local/bin
blood build -o ~/.local/bin/macmix
```

Make sure `~/.local/bin` is on your `PATH`, then check the install with
`macmix --version`. A build from source prints `(devel)`.

To update, run `git pull` and the `blood build` command again. To uninstall,
delete the binary.

## Tab completion

Completion fills in commands, flags, and the names of the outputs connected
right now. Homebrew installs the scripts for you. If completion doesn't work,
[set up Homebrew's completions](https://docs.brew.sh/Shell-Completion) in your
shell.

If you built MacMix from source, turn completion on yourself:

```sh
# fish
macmix completion fish > ~/.config/fish/completions/macmix.fish

# zsh: add to ~/.zshrc
autoload -Uz compinit && compinit   # skip if your ~/.zshrc already runs compinit
source <(macmix completion zsh)

# bash: add to ~/.bashrc, or to ~/.bash_profile for the macOS Terminal
eval "$(macmix completion bash)"
```

After you update a source build, run the fish command again so new commands
appear. The zsh and bash lines load the current script each time a shell starts.
