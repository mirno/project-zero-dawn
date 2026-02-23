{
  description = "Project Zero Dawn development environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-25.11";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs {
          inherit system;
        };
      in
      {
        devShells.default = pkgs.mkShell {
          packages = with pkgs; [
            age
            bash
            bun
            direnv
            git
            go
            gopls
            gotools
            gnumake
            jq
            nodejs
            python3
            ripgrep
            sops
          ];

          shellHook = ''
            export PZD_MODEL="''${PZD_MODEL:-gpt-5}"
            echo "Project Zero Dawn shell ready (nixos-25.11)."
          '';
        };
      }
    );
}
