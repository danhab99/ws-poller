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
            vendorHash = "sha256-pQpattmS9VmO3ZIQUFn66az8GSmB4IvYhTTCFn6SUmo=";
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
