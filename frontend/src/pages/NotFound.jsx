import { Link } from "react-router-dom";
import { FiArrowLeft } from "react-icons/fi";
import Button from "../components/Button/Button";

export default function NotFound() {
  return (
    <div className="flex-1 flex items-center justify-center">
      <div className="text-center px-4">
        <h1 className="text-6xl font-bold text-gray-300 dark:text-gray-600 mb-4">
          404
        </h1>
        <h2 className="text-xl font-semibold text-gray-700 dark:text-gray-300 mb-2">
          Page introuvable
        </h2>
        <p className="text-gray-500 dark:text-gray-400 mb-6">
          La page que vous cherchez n'existe pas.
        </p>
        <Link to="/">
          <Button variant="primary">
            <FiArrowLeft className="w-4 h-4 mr-1" />
            Retour à l'accueil
          </Button>
        </Link>
      </div>
    </div>
  );
}
