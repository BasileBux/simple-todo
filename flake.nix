{
  description = "todo: a tiny mobile web editor/viewer for one markdown todo file";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  outputs = {
    self,
    nixpkgs,
  }: let
    systems = [
      "x86_64-linux"
      "aarch64-linux"
    ];
    forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f (import nixpkgs {inherit system;}));
  in {
    packages = forAllSystems (pkgs: {
      default = pkgs.callPackage ./default.nix {};
    });

    devShells = forAllSystems (pkgs: {
      default = pkgs.mkShell {
        packages = with pkgs; [
          go
          gopls
          gofumpt
          golangci-lint
          marksman
          alejandra
          prettier
          vscode-langservers-extracted
        ];
        shellHook = ''
          echo "todo dev shell — run 'go run .' to start the server"
        '';
      };
    });
  };
}
