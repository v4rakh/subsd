{
  description = "subsd flake";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    flake-parts.url = "github:hercules-ci/flake-parts";
  };

  outputs =
    inputs@{
      flake-parts,
      nixpkgs,
      self,
      ...
    }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = [
        "x86_64-linux"
        "aarch64-linux"
      ];

      perSystem =
        { pkgs, config, ... }:
        let
          version = "0.5.2";
          frontend = pkgs.stdenv.mkDerivation (finalAttrs: {
            pname = "subsd-ui";
            inherit version;
            src = ./frontend;

            nativeBuildInputs = with pkgs; [
              nodejs_24
              pnpm_12
              pnpmConfigHook
            ];

            pnpmDeps = pkgs.fetchPnpmDeps {
              inherit (finalAttrs)
                pname
                version
                src
                ;
              fetcherVersion = 4;
              hash = "sha256-Q6ib3xCBmwXIfmBgz90n2nyCjcXq73S0qlOuA9+pefI=";
            };

            buildPhase = ''
              runHook preBuild
              pnpm build
              runHook postBuild
            '';

            installPhase = ''
              runHook preInstall
              mkdir -p $out
              cp -r ../web/dist $out/
              runHook postInstall
            '';
          });
        in
        {
          packages.frontend = frontend;

          packages.server = pkgs.buildGoModule {
            pname = "subsd";
            inherit version;
            src = ./.;
            go = pkgs.go_1_26;
            doCheck = false;
            vendorHash = "sha256-l7Is4B2fXTjofpTwe85zIvvSUQiTXFKXxFatW041cvg=";
            ldflags = [
              "-s"
              "-w"
            ];

            preBuild = ''
              mkdir -p web
              cp -r ${frontend}/dist web/
            '';
            buildInputs = [ frontend ];
          };

          packages.default = config.packages.server;

          devShells.default = pkgs.mkShell {
            packages = with pkgs; [
              git-cliff
              gnumake
              go_1_26
              golangci-lint
              govulncheck
              grype
              nodejs_24
              pnpm_12
            ];
          };
        };

      flake = {
        nixosModules.default = import ./nix/module.nix {
          inherit self;
          lib = nixpkgs.lib;
        };

        homeManagerModules.default = import ./nix/hm-module.nix {
          inherit self;
          lib = nixpkgs.lib;
        };
      };
    };
}
