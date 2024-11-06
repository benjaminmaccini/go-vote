{
  description = "go-vote development environment";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
    devshell.url = "github:numtide/devshell";
  };

  outputs = { self, nixpkgs, flake-utils, devshell }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs {
          inherit system;
          overlays = [ devshell.overlays.default ];
        };

        # Define environment variables here
        envVars = {
          DATABASE_URL = "go-vote.sqlite";
          GO_VOTE_PORT = "1337";
          LOG_LEVEL = "INFO";
        };

        # Go package
        package = pkgs.buildGoModule {
          pname = "go-vote";
          version = "0.1.0";
          src = ./.;
          vendorHash = null;
        };
      in
      {
        packages = {
          default = package;

          docker = pkgs.dockerTools.buildImage {
            name = "go-vote";
            tag = "latest";

            copyToRoot = pkgs.buildEnv {
              name = "image-root";
              paths = [ package ];
              pathsToLink = [ "/bin" ];
            };

            config = {
              Cmd = [ "/bin/go-vote" ];
              ExposedPorts = {
                "${envVars.GO_VOTE_PORT}/tcp" = {};
              };
              Env = builtins.attrValues (builtins.mapAttrs (name: value: "${name}=${value}") envVars);
            };
          };
        };

        devShells.default = pkgs.devshell.mkShell {
          name = "go-vote-shell";

          packages = with pkgs; [
            go
            gopls
            go-tools
            golangci-lint
            dbmate
            sqlc
            python3
            hurl
            entr
            silver-searcher
            sqlite
          ];

          env = [
            {
              name = "DATABASE_URL";
              value = envVars.DATABASE_URL;
            }
            {
              name = "GO_VOTE_PORT";
              value = envVars.GO_VOTE_PORT;
            }
            {
              name = "LOG_LEVEL";
              value = envVars.LOG_LEVEL;
            }
            {
              name = "GOPATH";
              value = "";
            }
          ];

          commands = [
            {
              name = "h";
              command = "make help";
              help = "Show available make targets";
            }
          ];
        };
      });
}
