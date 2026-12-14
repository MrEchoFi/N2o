/*
Copyright © 2026 MrEchoFi github.com/MrEchoFi
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MrEchoFi/n2o/internal/render"
	"github.com/MrEchoFi/n2o/internal/world"

	"github.com/spf13/cobra"
)

var (
	replaceWorld   string
	replaceID      string
	replaceModel   string
	replacePreview bool
)

// replaceCmd represents the replace command
var replaceCmd = &cobra.Command{
	Use:   "replace",
	Short: "Replace one building placeholder box with a 3D model",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		//fmt.Println("replace called")
		//Building ID & Model check error handling or check option
		if strings.TrimSpace(replaceID) == "" {
			return fmt.Errorf("--id is required!!")

		}
		if strings.TrimSpace(replaceModel) == "" {
			return fmt.Errorf("--model is required!!!")

		}

		//for empty building ID & empty model the cmd will show the error at first

		absWorld, err := filepath.Abs(replaceWorld)
		if err != nil {
			return fmt.Errorf("resolve world path: %w", err)
		}
		absModel, err := filepath.Abs(replaceModel)
		if err != nil {
			return fmt.Errorf("resolve model path: %w", err)
		}
		if _, err := os.Stat(absModel); err != nil {
			return fmt.Errorf("model file not found: %w", err)
		}

		ext := strings.ToLower(filepath.Ext(absModel))
		if !world.SupportedModelExtension(ext) {
			return fmt.Errorf("unsupported model extension %q; use .glb, .gltf, .obj, .iqm, .vox or .m3d", ext)
		}

		w, err := world.Load(absWorld)
		if err != nil {
			return err
		}

		// Store a path relative to world.json so the project can be moved as a folder.
		relModel, err := filepath.Rel(filepath.Dir(absWorld), absModel)
		if err != nil {
			return fmt.Errorf("make model path relative to world file: %w", err)
		}
		relModel = filepath.ToSlash(relModel)

		found := false
		for i := range w.Buildings {
			if w.Buildings[i].ID == replaceID {
				w.Buildings[i].Model = relModel
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("building ID %q was not found in %s", replaceID, absWorld)
		}

		if err := world.Save(absWorld, w); err != nil {
			return err
		}

		fmt.Printf("Replaced placeholder %s with model %s\n", replaceID, relModel)
		if replacePreview {
			return render.Open(absWorld, w)
		}
		return nil

	},
}

func init() {
	rootCmd.AddCommand(replaceCmd)

	replaceCmd.Flags().StringVarP(&replaceWorld, "world", "w", "assets/world.json", "world JSON file")
	replaceCmd.Flags().StringVar(&replaceID, "id", "", "building placeholder ID, e.g. BLD-001")
	replaceCmd.Flags().StringVar(&replaceModel, "model", "", "3D model file, preferably .glb or .gltf")
	replaceCmd.Flags().BoolVar(&replacePreview, "preview", true, "open the 3D preview after replacement")
	_ = replaceCmd.MarkFlagRequired("id")
	_ = replaceCmd.MarkFlagRequired("model")

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// replaceCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// replaceCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
