{
  description = "A simple todo CLI";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-26.11";

  outputs =
    { self, nixpkgs }:
    let
      # nixpkgs 26.11 dropped x86_64-darwin.
      systems = [
        "aarch64-darwin"
        "aarch64-linux"
        "x86_64-linux"
      ];
    in
    {
      packages = nixpkgs.lib.genAttrs systems (system: {
        default = nixpkgs.legacyPackages.${system}.buildGoModule rec {
          pname = "surukoto";
          version = "0-unstable-${self.shortRev or "dirty"}";
          src = self;

          # Changes with go.mod. Set it to nixpkgs.lib.fakeHash and build to get the new value.
          vendorHash = "sha256-bvEFvLGHgZLlc5/VJLM2D3G1Oetlk5nx4slBMbXVo7U=";

          env.CGO_ENABLED = 0;

          # The tests of scripts/next-version make repositories.
          nativeCheckInputs = [ nixpkgs.legacyPackages.${system}.gitMinimal ];

          ldflags = [
            "-s"
            "-w"
            "-X main.version=${version}"
          ];

          postInstall = "mv $out/bin/surukoto $out/bin/suru";

          meta = {
            description = "Simple todo CLI";
            homepage = "https://github.com/hrkmtsmt/surukoto";
            license = nixpkgs.lib.licenses.mit;
            mainProgram = "suru";
          };
        };
      });
    };
}
