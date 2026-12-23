{
  description = "Flake for github:mahyarmirrashed/purelymask";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-25.11";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            go
            golangci-lint
            lefthook
            prettier
            nodejs-slim_22
            pnpm
          ];
          shellHook = ''
            export PATH="$PATH:$(pnpm bin)"
          '';
        };
      }
    );
}
