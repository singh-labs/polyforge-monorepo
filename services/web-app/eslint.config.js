import js from "@eslint/js";
import react from "eslint-plugin-react";
import tsParser from "@typescript-eslint/parser";
import tsPlugin from "@typescript-eslint/eslint-plugin";

export default [
  {
    ignores: ["dist/**"],
  },
  {
    files: ["**/*.{ts,tsx}"],
  },
  js.configs.recommended,
  {
    languageOptions: {
      parser: tsParser,
      parserOptions: {
        ecmaVersion: "latest",
        sourceType: "module",
        ecmaFeatures: { jsx: true },
      },
      globals: {
        clearInterval: "readonly",
        console: "readonly",
        document: "readonly",
        fetch: "readonly",
        setInterval: "readonly",
      },
    },
    plugins: {
      "@typescript-eslint": tsPlugin,
      react,
    },
    settings: {
      react: { version: "detect" },
    },
    rules: {
      "react/jsx-uses-react": "off",
      "react/react-in-jsx-scope": "off",
    },
  },
];
