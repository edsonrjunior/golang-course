class recursivas {
    public static void main(String [] args){
        System.out.println(recursivo(13));
    }

    public static int recursivo(int posicao){
        if (posicao <= 1) return posicao;

        return recursivo(posicao - 1) + recursivo(posicao - 2);
    }
}