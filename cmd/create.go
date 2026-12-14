/*
Copyright © 2026 MrEchoFi github.com/MrEchoFi
*/
package cmd

import (
	"fmt"

	"github.com/MrEchoFi/n2o/internal/render"
	"github.com/MrEchoFi/n2o/internal/world"
	"github.com/spf13/cobra"
)

var (
	createOut       string
	createName      string
	createRows      int
	createCols      int
	createSpacing   float32
	createRoadWidth float32
	createSeed      int64
	createPreview   bool
)

// createCmd represents the create command
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Generate a 3D city world made of editable building boxes",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if createRows < 1 || createRows > 40 || createCols < 1 || createCols > 40 {
			return fmt.Errorf("--rows & --cols must be between 1 and 40 *_*")
		}
		if createSpacing <= 0 || createRoadWidth <= 0 || createRoadWidth >= createSpacing/2 {
			return fmt.Errorf("--road-width must be greater than zero & smaller than half of --spacing")
		}

		w := world.Generate(world.GenerateOptions{
			Name:      createName,
			Rows:      createRows,
			Cols:      createCols,
			Spacing:   createSpacing,
			RoadWidth: createRoadWidth,
			Seed:      createSeed,
		})

		if err := world.Save(createOut, w); err != nil {
			return err
		}
		fmt.Printf("World created: %s\n", createOut)
		fmt.Printf("Building placeholders: %d\n", len(w.Buildings))

		if createPreview {
			return render.Open(createOut, w)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().StringVarP(&createOut, "out", "o", "assets/world.json", "output world")
	createCmd.Flags().StringVar(&createName, "name", "<your game district name>", "world display")
	createCmd.Flags().IntVar(&createRows, "rows", 6, "number of building rows")
	createCmd.Flags().IntVar(&createCols, "cols", 6, "number of building columns")
	createCmd.Flags().Float32Var(&createSpacing, "spacing", 30, "distance between buildings centres in world units")
	createCmd.Flags().Float32Var(&createRoadWidth, "road-width", 9, "road width in world units")
	createCmd.Flags().Int64Var(&createSeed, "seed", 42, "random seed for repeatable building sizes")
	createCmd.Flags().BoolVar(&createPreview, "preview", true, "open the 3D preview after generating the WORLD")
}
