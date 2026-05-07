{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachSystem flake-utils.lib.defaultSystems (system:
      let
        pkgs = import nixpkgs {
          inherit system;
          config.allowUnfree = true;
        };
        lib = pkgs.lib;

      in {
        packages = {
          default = pkgs.buildGoModule {
            pname = "ws-poller";
            version = "0.1.0";
            src = ./.;
            vendorHash = "sha256-iVGS9bvZ01AKuaFt1XLOKp6gW1NnPYTk0LoZzjsNmTg==";
          };
        };

        devShells = {
          default = pkgs.mkShell {
            packages = with pkgs; [
              gnumake
              go
              gopls
              websocat
            ];
          };
        };
      });
}
